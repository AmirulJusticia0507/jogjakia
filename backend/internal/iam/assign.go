package iam

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrForbidden    = errors.New("role assignment is not permitted")
	ErrIneligible   = errors.New("target user is not eligible for role assignment")
	ErrInvalidScope = errors.New("role scope is invalid")
)

// AssignRole applies the DIY -> kabkota -> faskes -> nakes assignment hierarchy.
// actorID must come from a trusted, validated server session, never request input.
func AssignRole(ctx context.Context, pool *pgxpool.Pool, actorID, targetID, roleCode, regionID, facilityID string) error {
	if actorID == "" || targetID == "" || actorID == targetID {
		return ErrForbidden
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin role assignment: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userType, verificationStatus string
	if err := tx.QueryRow(ctx, `SELECT user_type, verification_status FROM users WHERE id = $1::uuid FOR UPDATE`, targetID).Scan(&userType, &verificationStatus); err != nil {
		return fmt.Errorf("load target user: %w", err)
	}
	if userType != "ASN_DIY" && !strings.HasPrefix(verificationStatus, "verified_") {
		return ErrIneligible
	}

	var actorRole, actorRegion, actorFacility string
	switch roleCode {
	case "kia.kabkota":
		actorRole = "kia.diy"
		if regionID == "" || facilityID != "" {
			return ErrInvalidScope
		}
		var level, parentID string
		if err := tx.QueryRow(ctx, `SELECT child.level, parent.code FROM regions child JOIN regions parent ON parent.id = child.parent_id WHERE child.id = $1::uuid FOR SHARE OF child`, regionID).Scan(&level, &parentID); err != nil || level != "KABKOTA" || parentID != "34" {
			return ErrInvalidScope
		}
	case "kia.faskes":
		actorRole = "kia.kabkota"
		if facilityID == "" || regionID != "" {
			return ErrInvalidScope
		}
		if err := tx.QueryRow(ctx, `SELECT region_id::text FROM facilities WHERE id = $1::uuid AND is_active FOR SHARE`, facilityID).Scan(&actorRegion); err != nil {
			return ErrInvalidScope
		}
	case "kia.nakes":
		actorRole = "kia.faskes"
		if facilityID == "" || regionID != "" {
			return ErrInvalidScope
		}
		var facilityActive bool
		if err := tx.QueryRow(ctx, `SELECT is_active FROM facilities WHERE id = $1::uuid FOR SHARE`, facilityID).Scan(&facilityActive); err != nil || !facilityActive {
			return ErrInvalidScope
		}
		actorFacility = facilityID
	default:
		return ErrInvalidScope
	}

	query := `SELECT 1 FROM user_role_assignments WHERE user_id = $1::uuid AND role_code = $2 AND is_active`
	args := []any{actorID, actorRole}
	switch actorRole {
	case "kia.diy":
		query += ` AND scope_region_id IS NULL AND scope_facility_id IS NULL`
	case "kia.kabkota":
		query += ` AND scope_region_id = $3::uuid AND scope_facility_id IS NULL`
		args = append(args, actorRegion)
	case "kia.faskes":
		query += ` AND scope_facility_id = $3::uuid`
		args = append(args, actorFacility)
	}
	var authorized bool
	err = tx.QueryRow(ctx, query+` LIMIT 1 FOR SHARE`, args...).Scan(new(int))
	if errors.Is(err, pgx.ErrNoRows) {
		authorized = false
	} else if err != nil {
		return fmt.Errorf("check assigning authority: %w", err)
	} else {
		authorized = true
	}
	if !authorized {
		return ErrForbidden
	}

	var scopeRegion, scopeFacility any
	if regionID != "" {
		scopeRegion = regionID
	}
	if facilityID != "" {
		scopeFacility = facilityID
	}
	if _, err := tx.Exec(ctx, `INSERT INTO user_role_assignments (user_id, role_code, scope_region_id, scope_facility_id, assigned_by) VALUES ($1::uuid, $2, $3::uuid, $4::uuid, $5::uuid)`, targetID, roleCode, scopeRegion, scopeFacility, actorID); err != nil {
		return fmt.Errorf("save role assignment: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit role assignment: %w", err)
	}
	return nil
}
