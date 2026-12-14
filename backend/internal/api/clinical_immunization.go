package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/AmirulJusticia0507/jogjakia/backend/internal/auth"
	"github.com/AmirulJusticia0507/jogjakia/backend/internal/clinical"
)

func (h *Handlers) recordClinicalImmunization(w http.ResponseWriter, r *http.Request) {
	actorID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input struct {
		FacilityID     string `json:"facility_id"`
		VaccineCode    string `json:"vaccine_code"`
		DoseNumber     *int16 `json:"dose_number"`
		OccurredAt     string `json:"occurred_at"`
		LotNumber      string `json:"lot_number"`
		ExpirationDate string `json:"expiration_date"`
		ReasonCode     string `json:"reason_code"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	occurredAt, err := time.Parse(time.RFC3339, input.OccurredAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_occurred_at")
		return
	}
	var expirationDate *time.Time
	if input.ExpirationDate != "" {
		value, err := time.Parse("2006-01-02", input.ExpirationDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_expiration_date")
			return
		}
		expirationDate = &value
	}
	result, err := clinical.RecordImmunization(r.Context(), h.Pool, clinical.ImmunizationInput{
		ActorID: actorID, FacilityID: input.FacilityID, EpisodeID: r.PathValue("episodeID"),
		VaccineCode: input.VaccineCode, DoseNumber: input.DoseNumber, OccurredAt: occurredAt,
		LotNumber: input.LotNumber, ExpirationDate: expirationDate, ReasonCode: input.ReasonCode,
	})
	switch {
	case errors.Is(err, clinical.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_immunization")
	case errors.Is(err, clinical.ErrForbidden):
		writeError(w, http.StatusForbidden, "clinical_facility_assignment_required")
	case err != nil:
		writeClinicalDatabaseError(w, err, "immunization_failed", "immunization_conflict")
	default:
		writeJSON(w, http.StatusCreated, result)
	}
}

func (h *Handlers) recordKIPI(w http.ResponseWriter, r *http.Request) {
	actorID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input struct {
		FacilityID  string `json:"facility_id"`
		EncounterID string `json:"encounter_id"`
		OccurredAt  string `json:"occurred_at"`
		Description string `json:"description"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	occurredAt, err := time.Parse(time.RFC3339, input.OccurredAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_occurred_at")
		return
	}
	result, err := clinical.RecordKIPI(r.Context(), h.Pool, clinical.KIPIInput{
		ActorID: actorID, FacilityID: input.FacilityID, ImmunizationID: r.PathValue("immunizationID"),
		EncounterID: input.EncounterID, OccurredAt: occurredAt, Description: input.Description,
	})
	switch {
	case errors.Is(err, clinical.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_kipi_report")
	case errors.Is(err, clinical.ErrForbidden):
		writeError(w, http.StatusForbidden, "clinical_facility_assignment_required")
	case err != nil:
		writeClinicalDatabaseError(w, err, "kipi_report_failed", "kipi_report_conflict")
	default:
		writeJSON(w, http.StatusCreated, result)
	}
}

func (h *Handlers) clinicalDashboardSummary(w http.ResponseWriter, r *http.Request) {
	actorID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	zone := time.FixedZone("Asia/Jakarta", 7*60*60)
	today := time.Now().In(zone)
	end := time.Date(today.Year(), today.Month(), today.Day()+1, 0, 0, 0, 0, zone)
	start := end.AddDate(0, 0, -30)
	if raw := strings.TrimSpace(r.URL.Query().Get("from")); raw != "" {
		parsed, err := parseLocalDashboardDate(raw, zone)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_from_date")
			return
		}
		start = parsed
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("to")); raw != "" {
		parsed, err := parseLocalDashboardDate(raw, zone)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_to_date")
			return
		}
		end = parsed.AddDate(0, 0, 1)
	}
	if !start.Before(end) || end.Sub(start) > 367*24*time.Hour {
		writeError(w, http.StatusBadRequest, "invalid_date_range")
		return
	}
	result, err := clinical.ClinicalDashboardSummary(r.Context(), h.Pool, actorID, start, end)
	switch {
	case errors.Is(err, clinical.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_date_range")
	case errors.Is(err, clinical.ErrDashboardForbidden):
		writeError(w, http.StatusForbidden, "clinical_dashboard_scope_required")
	case err != nil:
		writeClinicalDatabaseError(w, err, "clinical_dashboard_failed", "clinical_dashboard_conflict")
	default:
		writeJSON(w, http.StatusOK, result)
	}
}

func parseLocalDashboardDate(value string, zone *time.Location) (time.Time, error) {
	parsed, err := time.ParseInLocation("2006-01-02", value, zone)
	if err != nil {
		return time.Time{}, err
	}
	return parsed.UTC(), nil
}
