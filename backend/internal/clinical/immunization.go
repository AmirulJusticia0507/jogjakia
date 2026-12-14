package clinical

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ImmunizationInput struct {
	ActorID        string
	FacilityID     string
	EpisodeID      string
	VaccineCode    string
	DoseNumber     *int16
	OccurredAt     time.Time
	LotNumber      string
	ExpirationDate *time.Time
	ReasonCode     string
}

type ImmunizationResult struct {
	ID          string    `json:"id"`
	VaccineCode string    `json:"vaccine_code"`
	DoseNumber  *int16    `json:"dose_number,omitempty"`
	OccurredAt  time.Time `json:"occurred_at"`
}

type KIPIInput struct {
	ActorID        string
	FacilityID     string
	ImmunizationID string
	EncounterID    string
	OccurredAt     time.Time
	Description    string
}

type KIPIResult struct {
	ID             string    `json:"id"`
	ImmunizationID string    `json:"immunization_id"`
	OccurredAt     time.Time `json:"occurred_at"`
}

func RecordImmunization(ctx context.Context, pool *pgxpool.Pool, input ImmunizationInput) (ImmunizationResult, error) {
	input.VaccineCode = strings.TrimSpace(input.VaccineCode)
	input.LotNumber = strings.TrimSpace(input.LotNumber)
	input.ReasonCode = strings.TrimSpace(input.ReasonCode)
	if pool == nil || input.ActorID == "" || input.FacilityID == "" || input.EpisodeID == "" || input.VaccineCode == "" || input.OccurredAt.IsZero() || input.OccurredAt.After(time.Now()) {
		return ImmunizationResult{}, ErrInvalidInput
	}
	if input.DoseNumber != nil && (*input.DoseNumber < 1 || *input.DoseNumber > 100) {
		return ImmunizationResult{}, ErrInvalidInput
	}
	if input.ExpirationDate != nil && localCalendarDay(*input.ExpirationDate).Before(localCalendarDay(input.OccurredAt)) {
		return ImmunizationResult{}, ErrInvalidInput
	}
	if len(input.LotNumber) > 100 || len(input.ReasonCode) > 100 {
		return ImmunizationResult{}, ErrInvalidInput
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return ImmunizationResult{}, fmt.Errorf("begin immunization: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := requireNakesAtFacility(ctx, tx, input.ActorID, input.FacilityID); err != nil {
		return ImmunizationResult{}, err
	}
	var patientID, episodeType string
	err = tx.QueryRow(ctx, `
		SELECT e.patient_id::text, e.type_code
		FROM episode_of_care e
		WHERE e.id = $1::uuid AND e.managing_organization_id = $2::uuid
		  AND e.status = 'active' AND e.deleted_at IS NULL
		FOR UPDATE`, input.EpisodeID, input.FacilityID).Scan(&patientID, &episodeType)
	if errors.Is(err, pgx.ErrNoRows) {
		return ImmunizationResult{}, ErrInvalidInput
	}
	if err != nil {
		return ImmunizationResult{}, fmt.Errorf("load immunization episode: %w", err)
	}
	if episodeType == "CATIN" {
		return ImmunizationResult{}, ErrInvalidInput
	}
	var id, vaccineCode string
	err = tx.QueryRow(ctx, `
		INSERT INTO immunization (
			subject_id, episode_of_care_id, status, vaccine_code, dose_number, reason_code,
			lot_number, expiration_date, occurrence_date_time, performer_user_id, performer_name
		)
		SELECT $1::uuid, $2::uuid, 'completed', v.kfa_code, $3, NULLIF($4, ''),
			NULLIF($5, ''), $6::date, $7, u.id, u.full_name
		FROM ref_vaksin v CROSS JOIN users u
		WHERE v.kfa_code = $8 AND v.active AND v.dipakai AND u.id = $9::uuid
		RETURNING id::text, vaccine_code`,
		patientID, input.EpisodeID, input.DoseNumber, input.ReasonCode, input.LotNumber,
		nullableDate(input.ExpirationDate), input.OccurredAt, input.VaccineCode, input.ActorID,
	).Scan(&id, &vaccineCode)
	if errors.Is(err, pgx.ErrNoRows) {
		return ImmunizationResult{}, ErrInvalidInput
	}
	if err != nil {
		return ImmunizationResult{}, fmt.Errorf("save immunization: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return ImmunizationResult{}, fmt.Errorf("commit immunization: %w", err)
	}
	return ImmunizationResult{ID: id, VaccineCode: vaccineCode, DoseNumber: input.DoseNumber, OccurredAt: input.OccurredAt.UTC()}, nil
}

func RecordKIPI(ctx context.Context, pool *pgxpool.Pool, input KIPIInput) (KIPIResult, error) {
	input.Description = strings.TrimSpace(input.Description)
	if pool == nil || input.ActorID == "" || input.FacilityID == "" || input.ImmunizationID == "" || input.OccurredAt.IsZero() || input.OccurredAt.After(time.Now()) || len([]rune(input.Description)) < 3 || len([]rune(input.Description)) > 4000 {
		return KIPIResult{}, ErrInvalidInput
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return KIPIResult{}, fmt.Errorf("begin KIPI report: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := requireNakesAtFacility(ctx, tx, input.ActorID, input.FacilityID); err != nil {
		return KIPIResult{}, err
	}
	var subjectID string
	err = tx.QueryRow(ctx, `
		SELECT i.subject_id::text
		FROM immunization i JOIN episode_of_care e ON e.id = i.episode_of_care_id
		WHERE i.id = $1::uuid AND e.managing_organization_id = $2::uuid
		  AND i.status = 'completed' AND i.deleted_at IS NULL AND e.deleted_at IS NULL
		FOR UPDATE OF i`, input.ImmunizationID, input.FacilityID).Scan(&subjectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return KIPIResult{}, ErrInvalidInput
	}
	if err != nil {
		return KIPIResult{}, fmt.Errorf("validate KIPI immunization: %w", err)
	}
	var detail []byte
	detail, err = json.Marshal(map[string]string{"description": input.Description})
	if err != nil {
		return KIPIResult{}, fmt.Errorf("encode KIPI details: %w", err)
	}
	var encounter any
	if strings.TrimSpace(input.EncounterID) != "" {
		var linked bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM encounter WHERE id = $1::uuid AND subject_id = $2::uuid AND service_provider_id = $3::uuid AND deleted_at IS NULL)`, input.EncounterID, subjectID, input.FacilityID).Scan(&linked); err != nil {
			return KIPIResult{}, fmt.Errorf("validate KIPI encounter: %w", err)
		}
		if !linked {
			return KIPIResult{}, ErrInvalidInput
		}
		encounter = input.EncounterID
	}
	var result KIPIResult
	err = tx.QueryRow(ctx, `
		INSERT INTO kipi_event (subject_id, immunization_id, encounter_id, occurred_at, detail, created_by_user_id, created_by_name)
		SELECT $1::uuid, i.id, $3::uuid, $4, $5::jsonb, u.id, u.full_name
		FROM immunization i CROSS JOIN users u
		WHERE i.id = $2::uuid AND u.id = $6::uuid
		RETURNING id::text, immunization_id::text, occurred_at`,
		subjectID, input.ImmunizationID, encounter, input.OccurredAt, string(detail), input.ActorID,
	).Scan(&result.ID, &result.ImmunizationID, &result.OccurredAt)
	if err != nil {
		return KIPIResult{}, fmt.Errorf("save KIPI report: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return KIPIResult{}, fmt.Errorf("commit KIPI report: %w", err)
	}
	result.OccurredAt = result.OccurredAt.UTC()
	return result, nil
}
