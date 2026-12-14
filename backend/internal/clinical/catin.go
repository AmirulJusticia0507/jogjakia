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
	ErrCatinScreeningRequired = errors.New("Catin tetanus screening is required")
	ErrCatinTdComplete        = errors.New("tetanus status is already complete")
)

type CatinScreening struct {
	ID            string `json:"id"`
	TetanusStatus string `json:"tetanus_status"`
}

type CatinTdDose struct {
	ID          string `json:"id"`
	DoseNumber  int    `json:"dose_number"`
	VaccineCode string `json:"vaccine_code"`
}

func RecordCatinScreening(ctx context.Context, pool *pgxpool.Pool, actorID, facilityID, episodeID string, screenedAt time.Time, status string) (CatinScreening, error) {
	status = strings.ToUpper(strings.TrimSpace(status))
	if pool == nil || actorID == "" || facilityID == "" || episodeID == "" || screenedAt.IsZero() || screenedAt.After(time.Now()) || !validTetanusStatus(status) {
		return CatinScreening{}, ErrInvalidInput
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return CatinScreening{}, fmt.Errorf("begin Catin screening: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := requireNakesAtFacility(ctx, tx, actorID, facilityID); err != nil {
		return CatinScreening{}, err
	}
	var patientGender string
	err = tx.QueryRow(ctx, `
		SELECT p.gender FROM episode_of_care e JOIN patient p ON p.id = e.patient_id
		WHERE e.id = $1::uuid AND e.type_code = 'CATIN' AND e.status = 'active'
		  AND e.managing_organization_id = $2::uuid AND e.deleted_at IS NULL AND p.deleted_at IS NULL
		FOR UPDATE OF e`, episodeID, facilityID).Scan(&patientGender)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && patientGender != "female") {
		return CatinScreening{}, ErrInvalidInput
	}
	if err != nil {
		return CatinScreening{}, fmt.Errorf("lock Catin episode: %w", err)
	}
	var result CatinScreening
	err = tx.QueryRow(ctx, `
		INSERT INTO catin_screening (episode_of_care_id, screened_at, tetanus_status, created_by_user_id)
		VALUES ($1::uuid, $2, $3, $4::uuid)
		RETURNING id::text, tetanus_status`, episodeID, screenedAt, status, actorID).Scan(&result.ID, &result.TetanusStatus)
	if err != nil {
		return CatinScreening{}, fmt.Errorf("save Catin screening: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return CatinScreening{}, fmt.Errorf("commit Catin screening: %w", err)
	}
	return result, nil
}

// RecordCatinTd records an administered Td product after a tetanus-status
// screening. It records actual doses only; it does not prescribe a schedule.
func RecordCatinTd(ctx context.Context, pool *pgxpool.Pool, actorID, facilityID, episodeID, vaccineCode string, doseNumber int, occurredAt time.Time, lotNumber string, expirationDate *time.Time) (CatinTdDose, error) {
	vaccineCode = strings.TrimSpace(vaccineCode)
	lotNumber = strings.TrimSpace(lotNumber)
	if pool == nil || actorID == "" || facilityID == "" || episodeID == "" || vaccineCode == "" || doseNumber < 1 || doseNumber > 5 || occurredAt.IsZero() || occurredAt.After(time.Now()) || (expirationDate != nil && localCalendarDay(*expirationDate).Before(localCalendarDay(occurredAt))) {
		return CatinTdDose{}, ErrInvalidInput
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return CatinTdDose{}, fmt.Errorf("begin Catin Td dose: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := requireNakesAtFacility(ctx, tx, actorID, facilityID); err != nil {
		return CatinTdDose{}, err
	}
	var patientID, patientGender, status string
	err = tx.QueryRow(ctx, `
		SELECT p.id::text, p.gender, COALESCE((
			SELECT s.tetanus_status FROM catin_screening s
			WHERE s.episode_of_care_id = e.id AND s.screened_at <= $3
			ORDER BY s.screened_at DESC, s.created_at DESC LIMIT 1
		), '')
		FROM episode_of_care e JOIN patient p ON p.id = e.patient_id
		WHERE e.id = $1::uuid AND e.type_code = 'CATIN' AND e.status = 'active'
		  AND e.managing_organization_id = $2::uuid AND e.deleted_at IS NULL AND p.deleted_at IS NULL
		FOR UPDATE OF e`, episodeID, facilityID, occurredAt).Scan(&patientID, &patientGender, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return CatinTdDose{}, ErrInvalidInput
	}
	if err != nil {
		return CatinTdDose{}, fmt.Errorf("lock Catin episode for Td: %w", err)
	}
	if patientGender != "female" {
		return CatinTdDose{}, ErrInvalidInput
	}
	if status == "" {
		return CatinTdDose{}, ErrCatinScreeningRequired
	}
	if status == "T5" {
		return CatinTdDose{}, ErrCatinTdComplete
	}
	var active bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM ref_vaksin WHERE kfa_code = $1 AND vaccine_group = 'TD' AND active)`, vaccineCode).Scan(&active); err != nil {
		return CatinTdDose{}, fmt.Errorf("validate Td KFA code: %w", err)
	}
	if !active {
		return CatinTdDose{}, ErrInvalidInput
	}
	var duplicateDose bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM immunization
		WHERE episode_of_care_id = $1::uuid AND reason_code = 'CATIN_TD'
		  AND status = 'completed' AND deleted_at IS NULL AND dose_number = $2)`,
		episodeID, doseNumber).Scan(&duplicateDose); err != nil {
		return CatinTdDose{}, fmt.Errorf("check duplicate Catin Td dose: %w", err)
	}
	if duplicateDose {
		return CatinTdDose{}, ErrInvalidInput
	}
	var result CatinTdDose
	err = tx.QueryRow(ctx, `
		INSERT INTO immunization (
			subject_id, episode_of_care_id, status, vaccine_code, dose_number,
			reason_code, lot_number, expiration_date, occurrence_date_time, performer_user_id, performer_name
		)
		SELECT $1::uuid, $2::uuid, 'completed', v.kfa_code, $3, 'CATIN_TD', NULLIF($4, ''), $5::date, $6, u.id, u.full_name
		FROM ref_vaksin v CROSS JOIN users u
		WHERE v.kfa_code = $7 AND v.vaccine_group = 'TD' AND v.active AND u.id = $8::uuid
		RETURNING id::text, dose_number, vaccine_code`, patientID, episodeID, doseNumber, lotNumber, nullableDate(expirationDate), occurredAt, vaccineCode, actorID).Scan(&result.ID, &result.DoseNumber, &result.VaccineCode)
	if err != nil {
		return CatinTdDose{}, fmt.Errorf("save Catin Td dose: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return CatinTdDose{}, fmt.Errorf("commit Catin Td dose: %w", err)
	}
	return result, nil
}

func validTetanusStatus(status string) bool {
	switch status {
	case "T0", "T1", "T2", "T3", "T4", "T5":
		return true
	default:
		return false
	}
}

func nullableDate(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.Format("2006-01-02")
}
