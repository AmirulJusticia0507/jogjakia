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

type BirthOutcome struct {
	Outcome    string           `json:"outcome"` // live_birth or stillbirth
	BirthOrder int16            `json:"birth_order"`
	Infant     *TemporaryInfant `json:"infant,omitempty"`
}

type PregnancyOutcome struct {
	TypeCode    string         `json:"type_code"` // persalinan, abortus, or kematian
	OccurredAt  time.Time      `json:"occurred_at"`
	MotherAlive *bool          `json:"mother_alive"`
	Births      []BirthOutcome `json:"births,omitempty"`
}

type NewbornEpisode struct {
	PatientID string `json:"patient_id"`
	EpisodeID string `json:"episode_id"`
}

type PregnancyOutcomeResult struct {
	PNCEpisodeID string           `json:"pnc_episode_id,omitempty"`
	Newborns     []NewbornEpisode `json:"newborns"`
}

// RecordPregnancyOutcome closes the active ANC and records the outcome in one
// transaction. Delivery opens a maternal PNC episode when the mother is alive;
// it creates a temporary patient and neonatal episode for each live-born baby.
// Stillbirths remain in event detail and do not get a neonatal episode.
func RecordPregnancyOutcome(ctx context.Context, pool *pgxpool.Pool, actorID, facilityID, motherPatientID, ancEpisodeID string, outcome PregnancyOutcome) (PregnancyOutcomeResult, error) {
	var response PregnancyOutcomeResult
	response.Newborns = []NewbornEpisode{}
	outcome.TypeCode = strings.ToLower(strings.TrimSpace(outcome.TypeCode))
	if pool == nil || actorID == "" || facilityID == "" || motherPatientID == "" || ancEpisodeID == "" || outcome.OccurredAt.IsZero() || outcome.MotherAlive == nil {
		return response, ErrInvalidInput
	}
	if !validOutcome(outcome) {
		return response, ErrInvalidInput
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return response, fmt.Errorf("begin pregnancy outcome: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := requireNakesAtFacility(ctx, tx, actorID, facilityID); err != nil {
		return response, err
	}
	var hpht time.Time
	err = tx.QueryRow(ctx, `
		SELECT period_start
		FROM episode_of_care
		WHERE id = $1::uuid AND patient_id = $2::uuid
		  AND managing_organization_id = $3::uuid
		  AND type_code = 'ANC' AND status = 'active' AND deleted_at IS NULL
		FOR UPDATE`, ancEpisodeID, motherPatientID, facilityID).Scan(&hpht)
	if errors.Is(err, pgx.ErrNoRows) {
		return response, ErrInvalidInput
	}
	if err != nil {
		return response, fmt.Errorf("lock ANC episode: %w", err)
	}
	if outcome.OccurredAt.Before(hpht) {
		return response, ErrInvalidInput
	}
	birthDetails := make([]map[string]any, 0, len(outcome.Births))
	for _, birth := range outcome.Births {
		birthDetails = append(birthDetails, map[string]any{"birth_order": birth.BirthOrder, "outcome": birth.Outcome})
	}
	detail, err := json.Marshal(map[string]any{"mother_alive": *outcome.MotherAlive, "births": birthDetails})
	if err != nil {
		return response, fmt.Errorf("encode pregnancy outcome: %w", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO kejadian (id, subject_id, episode_of_care_id, jenis, occurred_at, detail, created_by_user_id)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, $3, $4, $5::jsonb, $6::uuid)`,
		motherPatientID, ancEpisodeID, outcome.TypeCode, outcome.OccurredAt, detail, actorID)
	if err != nil {
		return response, fmt.Errorf("record pregnancy outcome: %w", err)
	}
	result, err := tx.Exec(ctx, `
		UPDATE episode_of_care
		SET status = 'finished', period_end = $2::date, updated_at = now(), updated_by_user_id = $3::uuid
		WHERE id = $1::uuid AND status = 'active'`, ancEpisodeID, outcome.OccurredAt.Format("2006-01-02"), actorID)
	if err != nil {
		return response, fmt.Errorf("close ANC episode: %w", err)
	}
	if result.RowsAffected() != 1 {
		return response, ErrInvalidInput
	}
	if outcome.TypeCode == "persalinan" && *outcome.MotherAlive {
		response.PNCEpisodeID, err = insertEpisode(ctx, tx, actorID, motherPatientID, facilityID, ancEpisodeID, "PNC", outcome.OccurredAt)
		if err != nil {
			return response, err
		}
	}
	if outcome.TypeCode == "persalinan" {
		for _, birth := range outcome.Births {
			if birth.Outcome != "live_birth" {
				continue
			}
			infant := *birth.Infant
			infant.MotherPatientID = motherPatientID
			infant.BirthOrder = birth.BirthOrder
			infant.Name = strings.TrimSpace(infant.Name)
			infant.Gender = strings.TrimSpace(infant.Gender)
			birthLocal := outcome.OccurredAt.In(time.FixedZone("Asia/Jakarta", 7*60*60))
			infant.BirthDate = birthLocal
			if infant.BirthTime == nil {
				infant.BirthTime = &birthLocal
			}
			babyID, err := createTemporaryInfantTx(ctx, tx, actorID, infant)
			if err != nil {
				return response, err
			}
			neonatalID, err := insertEpisode(ctx, tx, actorID, babyID, facilityID, ancEpisodeID, "NEONATAL", outcome.OccurredAt)
			if err != nil {
				return response, err
			}
			response.Newborns = append(response.Newborns, NewbornEpisode{PatientID: babyID, EpisodeID: neonatalID})
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return response, fmt.Errorf("commit pregnancy outcome: %w", err)
	}
	return response, nil
}

func insertEpisode(ctx context.Context, tx pgx.Tx, actorID, patientID, facilityID, parentEpisodeID, typeCode string, start time.Time) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO episode_of_care (
			patient_id, type_code, status, managing_organization_id, period_start,
			part_of_id, created_by_user_id, updated_by_user_id
		)
		VALUES ($1::uuid, $2, 'active', $3::uuid, $4::date, $5::uuid, $6::uuid, $6::uuid)
		RETURNING id::text`, patientID, typeCode, facilityID, start.Format("2006-01-02"), parentEpisodeID, actorID).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("create %s episode: %w", typeCode, err)
	}
	return id, nil
}

// RecordEpisodeDeath records a maternal or neonatal death and closes that
// subject's active PNC/NEONATAL episode atomically.
func RecordEpisodeDeath(ctx context.Context, pool *pgxpool.Pool, actorID, facilityID, patientID, episodeID string, occurredAt time.Time) error {
	if pool == nil || actorID == "" || facilityID == "" || patientID == "" || episodeID == "" || occurredAt.IsZero() {
		return ErrInvalidInput
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin death event: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := requireNakesAtFacility(ctx, tx, actorID, facilityID); err != nil {
		return err
	}
	var start time.Time
	var episodeType string
	err = tx.QueryRow(ctx, `
		SELECT period_start, type_code FROM episode_of_care
		WHERE id = $1::uuid AND patient_id = $2::uuid AND managing_organization_id = $3::uuid
		  AND status = 'active' AND deleted_at IS NULL AND type_code IN ('PNC', 'NEONATAL')
		FOR UPDATE`, episodeID, patientID, facilityID).Scan(&start, &episodeType)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && occurredAt.Before(start)) {
		return ErrInvalidInput
	}
	if err != nil {
		return fmt.Errorf("lock episode for death event: %w", err)
	}
	detail, _ := json.Marshal(map[string]string{"subject_type": episodeType})
	if _, err := tx.Exec(ctx, `
		INSERT INTO kejadian (id, subject_id, episode_of_care_id, jenis, occurred_at, detail, created_by_user_id)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'kematian', $3, $4::jsonb, $5::uuid)`, patientID, episodeID, occurredAt, detail, actorID); err != nil {
		return fmt.Errorf("record death event: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE episode_of_care SET status = 'finished', period_end = $2::date,
			updated_at = now(), updated_by_user_id = $3::uuid
		WHERE id = $1::uuid`, episodeID, occurredAt.Format("2006-01-02"), actorID); err != nil {
		return fmt.Errorf("close episode after death: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit death event: %w", err)
	}
	return nil
}

func validOutcome(outcome PregnancyOutcome) bool {
	switch outcome.TypeCode {
	case "persalinan":
		if len(outcome.Births) == 0 {
			return false
		}
		seen := map[int16]bool{}
		for _, birth := range outcome.Births {
			if birth.BirthOrder < 1 || seen[birth.BirthOrder] {
				return false
			}
			seen[birth.BirthOrder] = true
			if birth.Outcome == "stillbirth" {
				if birth.Infant != nil {
					return false
				}
				continue
			}
			if birth.Outcome != "live_birth" || birth.Infant == nil {
				return false
			}
			infant := birth.Infant
			if strings.TrimSpace(infant.Name) == "" || !validGender(strings.TrimSpace(infant.Gender)) {
				return false
			}
		}
		return len(seen) == len(outcome.Births)
	case "abortus":
		return len(outcome.Births) == 0
	case "kematian":
		return outcome.MotherAlive != nil && !*outcome.MotherAlive && len(outcome.Births) == 0
	default:
		return false
	}
}
