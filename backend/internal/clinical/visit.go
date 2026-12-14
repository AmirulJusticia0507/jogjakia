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

type VisitInput struct {
	FacilityID string
	EpisodeID  string
	ActorID    string
	OccurredAt time.Time
	ClassCode  string
	ReasonText string
	Note       string
}

type VisitResult struct {
	EncounterID string `json:"encounter_id"`
	VisitCode   string `json:"visit_code,omitempty"`
}

// RecordVisit derives the visit code from the locked episode, visit time, and
// prior visits. It never accepts a clinical visit code from the caller.
func RecordVisit(ctx context.Context, pool *pgxpool.Pool, input VisitInput) (VisitResult, error) {
	input.ClassCode = strings.ToUpper(strings.TrimSpace(input.ClassCode))
	input.ReasonText = strings.TrimSpace(input.ReasonText)
	input.Note = strings.TrimSpace(input.Note)
	if input.ClassCode == "" {
		input.ClassCode = "AMB"
	}
	if pool == nil || input.ActorID == "" || input.FacilityID == "" || input.EpisodeID == "" || input.OccurredAt.IsZero() || !validEncounterClass(input.ClassCode) {
		return VisitResult{}, ErrInvalidInput
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return VisitResult{}, fmt.Errorf("begin encounter: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := requireNakesAtFacility(ctx, tx, input.ActorID, input.FacilityID); err != nil {
		return VisitResult{}, err
	}
	var patientID, typeCode string
	var periodStart time.Time
	var birthAt *time.Time
	err = tx.QueryRow(ctx, `
		SELECT e.patient_id::text, e.type_code, e.period_start,
			CASE
				WHEN e.type_code = 'PNC' THEN (
					SELECT k.occurred_at FROM kejadian k
					WHERE k.episode_of_care_id = e.part_of_id AND k.jenis = 'persalinan' AND k.deleted_at IS NULL
					ORDER BY k.occurred_at DESC LIMIT 1
				)
				WHEN e.type_code = 'NEONATAL' THEN
					(p.birth_date + p.birth_time) AT TIME ZONE 'Asia/Jakarta'
				ELSE NULL
			END
		FROM episode_of_care e
		JOIN patient p ON p.id = e.patient_id
		WHERE e.id = $1::uuid AND e.managing_organization_id = $2::uuid
		  AND e.status = 'active' AND e.deleted_at IS NULL AND p.deleted_at IS NULL
		FOR UPDATE OF e`, input.EpisodeID, input.FacilityID).Scan(&patientID, &typeCode, &periodStart, &birthAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return VisitResult{}, ErrInvalidInput
	}
	if err != nil {
		return VisitResult{}, fmt.Errorf("lock episode for encounter: %w", err)
	}
	var birthCodeAnchor time.Time
	if birthAt != nil {
		birthCodeAnchor = *birthAt
	}
	if typeCode == "NEONATAL" && birthAt == nil {
		return VisitResult{}, fmt.Errorf("neonatal birth time is missing")
	}
	codes, err := priorVisitCodes(ctx, tx, input.EpisodeID, typeCode)
	if err != nil {
		return VisitResult{}, err
	}
	code, err := deriveVisitCode(typeCode, periodStart, birthCodeAnchor, input.OccurredAt, input.ReasonText, codes)
	if err != nil {
		return VisitResult{}, err
	}
	var encounterID string
	err = tx.QueryRow(ctx, `
		INSERT INTO encounter (
			subject_id, status, class_code, service_provider_id, participant_user_id,
			participant_name, period_start, period_end, identifier_system, identifier_value,
			reason_text, note, created_by_user_id, updated_by_user_id
		)
		SELECT $1::uuid, 'finished', $2, f.id, u.id, u.full_name, $3, $3,
			CASE WHEN $4 = '' THEN NULL ELSE 'episodeofcare/' || $5 END,
			NULLIF($4, ''), NULLIF($6, ''), NULLIF($7, ''), u.id, u.id
		FROM facilities f CROSS JOIN users u
		WHERE f.id = $8::uuid AND f.is_active AND u.id = $9::uuid
		RETURNING id::text`, patientID, input.ClassCode, input.OccurredAt, code, typeCode, input.ReasonText, input.Note, input.FacilityID, input.ActorID).Scan(&encounterID)
	if err != nil {
		return VisitResult{}, fmt.Errorf("create encounter: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO encounter_episode (encounter_id, episode_of_care_id) VALUES ($1::uuid, $2::uuid)`, encounterID, input.EpisodeID); err != nil {
		return VisitResult{}, fmt.Errorf("link encounter episode: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return VisitResult{}, fmt.Errorf("commit encounter: %w", err)
	}
	return VisitResult{EncounterID: encounterID, VisitCode: code}, nil
}

func priorVisitCodes(ctx context.Context, tx pgx.Tx, episodeID, typeCode string) ([]string, error) {
	rows, err := tx.Query(ctx, `
		SELECT e.identifier_value
		FROM encounter_episode ee JOIN encounter e ON e.id = ee.encounter_id
		WHERE ee.episode_of_care_id = $1::uuid AND e.deleted_at IS NULL
		  AND e.identifier_system = $2 AND e.identifier_value IS NOT NULL`, episodeID, "episodeofcare/"+typeCode)
	if err != nil {
		return nil, fmt.Errorf("read prior visit codes: %w", err)
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, fmt.Errorf("read prior visit code: %w", err)
		}
		result = append(result, code)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate prior visit codes: %w", err)
	}
	return result, nil
}

func deriveVisitCode(typeCode string, periodStart, birthAt, visitAt time.Time, reason string, prior []string) (string, error) {
	if visitAt.IsZero() {
		return "", ErrInvalidInput
	}
	switch typeCode {
	case "ANC":
		days := int(localCalendarDay(visitAt).Sub(localCalendarDay(periodStart)).Hours() / 24)
		if days < 0 {
			return "", ErrInvalidInput
		}
		switch {
		case days <= 84: // 0-12 completed weeks
			return nextUnused([]string{"K1"}, prior), nil
		case days <= 168: // greater than 12 weeks through 24 weeks
			return nextUnused([]string{"K2", "K3"}, prior), nil
		default:
			standard := []string{"K4", "K5", "K6"}
			if code := nextUnused(standard, prior); code != "" {
				return code, nil
			}
			if strings.TrimSpace(reason) != "" {
				return nextUnused([]string{"K7", "K8"}, prior), nil
			}
			return "", nil
		}
	case "PNC", "NEONATAL":
		code, err := PostpartumVisitCode(typeCode, birthAt, visitAt)
		if errors.Is(err, ErrNoVisitCode) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		if contains(prior, code) {
			return "", nil
		}
		return code, nil
	default:
		return "", nil
	}
}

func nextUnused(candidates, prior []string) string {
	for _, candidate := range candidates {
		if !contains(prior, candidate) {
			return candidate
		}
	}
	return ""
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func localCalendarDay(value time.Time) time.Time {
	jakarta := value.In(time.FixedZone("Asia/Jakarta", 7*60*60))
	return time.Date(jakarta.Year(), jakarta.Month(), jakarta.Day(), 0, 0, 0, 0, time.UTC)
}

func validEncounterClass(value string) bool {
	switch value {
	case "AMB", "FLD", "HH", "IMP", "EMER", "VR":
		return true
	default:
		return false
	}
}
