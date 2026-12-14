package clinical

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidInput = errors.New("invalid clinical registry input")
	ErrForbidden    = errors.New("clinical access forbidden")
)

// EstimatedDueDate applies the 280-day estimate from the first day of the last
// menstrual period. It is an estimate, not a clinical redating decision.
func EstimatedDueDate(hpht time.Time) (time.Time, error) {
	if hpht.IsZero() {
		return time.Time{}, ErrInvalidInput
	}
	return hpht.AddDate(0, 0, 280), nil
}

// TemporaryInfant is a local clinical subject created before an official
// identifier is available. The caller must provide the authenticated actor.
type TemporaryInfant struct {
	MotherPatientID string     `json:"-"`
	BirthOrder      int16      `json:"-"`
	Name            string     `json:"name"`
	BirthDate       time.Time  `json:"-"`
	BirthTime       *time.Time `json:"birth_time,omitempty"`
	Gender          string     `json:"gender"`
	BirthPlace      string     `json:"birth_place,omitempty"`
}

func createTemporaryInfantTx(ctx context.Context, tx pgx.Tx, actorID string, infant TemporaryInfant) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO patient (
			source, is_temporary_infant, mother_patient_id, birth_order,
			name_text, birth_date, birth_time, gender, birth_place, created_by_user_id
		)
		SELECT 'lokal', TRUE, mother.id, $2, $3, $4::date, $5::time, $6, NULLIF($7, ''), $8::uuid
		FROM patient mother
		WHERE mother.id = $1::uuid AND mother.deleted_at IS NULL
			AND NOT mother.is_temporary_infant
		RETURNING id::text`, infant.MotherPatientID, infant.BirthOrder, infant.Name, infant.BirthDate.Format("2006-01-02"), nullableTime(infant.BirthTime), infant.Gender, strings.TrimSpace(infant.BirthPlace), actorID).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("create temporary infant: %w", err)
	}
	return id, nil
}

// CreateInitialEpisode creates only Catin or ANC episodes. PNC and neonatal
// episodes are created by the atomic pregnancy outcome workflow.
// For ANC, startDate is HPHT; validation of HPHT corrections remains a clinical
// policy decision and must happen before this function is called.
func CreateInitialEpisode(ctx context.Context, pool *pgxpool.Pool, actorID, facilityID, patientID, typeCode string, startDate time.Time) (string, error) {
	typeCode = strings.ToUpper(strings.TrimSpace(typeCode))
	if pool == nil || actorID == "" || facilityID == "" || patientID == "" || startDate.IsZero() || (typeCode != "CATIN" && typeCode != "ANC") {
		return "", ErrInvalidInput
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("begin episode: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := requireNakesAtFacility(ctx, tx, actorID, facilityID); err != nil {
		return "", err
	}
	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO episode_of_care (
			patient_id, type_code, status, managing_organization_id, period_start,
			created_by_user_id, updated_by_user_id
		)
		SELECT p.id, $2, 'active', f.id, $4::date, $5::uuid, $5::uuid
		FROM patient p CROSS JOIN facilities f
		WHERE p.id = $1::uuid AND p.deleted_at IS NULL AND f.id = $3::uuid AND f.is_active
		RETURNING id::text`, patientID, typeCode, facilityID, startDate.Format("2006-01-02"), actorID).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("create episode: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("commit episode: %w", err)
	}
	return id, nil
}

func requireNakesAtFacility(ctx context.Context, tx pgx.Tx, actorID, facilityID string) error {
	var allowed bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM user_role_assignments a
			JOIN facilities f ON f.id = a.scope_facility_id AND f.is_active
			WHERE a.user_id = $1::uuid AND a.role_code = 'kia.nakes'
			  AND a.scope_facility_id = $2::uuid AND a.is_active
		)`, actorID, facilityID).Scan(&allowed)
	if err != nil {
		return fmt.Errorf("check clinical assignment: %w", err)
	}
	if !allowed {
		return ErrForbidden
	}
	return nil
}

func validGender(gender string) bool {
	switch gender {
	case "male", "female", "other", "unknown":
		return true
	default:
		return false
	}
}

func nullableTime(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.Format("15:04:05.999999")
}
