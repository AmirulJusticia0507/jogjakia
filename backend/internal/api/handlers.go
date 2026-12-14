package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/AmirulJusticia0507/jogjakia/backend/internal/auth"
	"github.com/AmirulJusticia0507/jogjakia/backend/internal/clinical"
	"github.com/AmirulJusticia0507/jogjakia/backend/internal/iam"
	"github.com/AmirulJusticia0507/jogjakia/backend/internal/verification"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handlers struct {
	Pool           *pgxpool.Pool
	ASNVerifier    *auth.OIDCVerifier
	NonASNVerifier *auth.OIDCVerifier
	Verification   *verification.Service
	Now            func() time.Time
}

func (h *Handlers) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /auth/exchange", h.exchangeASN)
	mux.HandleFunc("POST /auth/exchange/non-asn", h.exchangeNonASN)
	mux.HandleFunc("GET /wilayah", h.listWilayah)
	mux.HandleFunc("GET /faskes", h.listFaskes)
	mux.HandleFunc("GET /faskes/{id}", h.getFaskes)
	mux.Handle("POST /faskes", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.createFaskes)))
	mux.Handle("PUT /faskes/{id}", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.updateFaskes)))
	mux.HandleFunc("GET /dusun", h.listDusun)
	mux.Handle("POST /dusun", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.createDusun)))
	mux.Handle("PUT /dusun/{kode}", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.updateDusun)))
	mux.HandleFunc("GET /posyandu", h.listPosyandu)
	mux.Handle("POST /posyandu", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.createPosyandu)))
	mux.Handle("PUT /posyandu/{id}", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.updatePosyandu)))
	mux.Handle("DELETE /posyandu/{id}", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.deletePosyandu)))
	mux.HandleFunc("GET /profesi", h.listProfesi)
	mux.HandleFunc("GET /vaksin", h.listVaksin)
	mux.Handle("PUT /vaksin/{kfaCode}", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.updateVaksin)))
	mux.HandleFunc("GET /wilayah-kerja", h.listWilayahKerja)
	mux.Handle("PUT /wilayah-kerja/{desaKode}", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.setWilayahKerja)))
	mux.Handle("DELETE /wilayah-kerja/{desaKode}", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.deleteWilayahKerja)))
	mux.Handle("GET /me", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.me)))
	mux.Handle("POST /roles", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.assignRole)))
	mux.Handle("POST /clinical/episodes", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.createInitialEpisode)))
	mux.Handle("POST /clinical/episodes/{episodeID}/outcomes", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.recordPregnancyOutcome)))
	mux.Handle("POST /clinical/episodes/{episodeID}/deaths", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.recordEpisodeDeath)))
	mux.Handle("POST /clinical/episodes/{episodeID}/encounters", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.recordClinicalVisit)))
	mux.Handle("POST /clinical/episodes/{episodeID}/immunizations", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.recordClinicalImmunization)))
	mux.Handle("POST /clinical/immunizations/{immunizationID}/kipi", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.recordKIPI)))
	mux.Handle("GET /clinical/dashboard/summary", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.clinicalDashboardSummary)))
	mux.Handle("POST /clinical/episodes/{episodeID}/catin-screening", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.recordCatinScreening)))
	mux.Handle("POST /clinical/episodes/{episodeID}/immunizations/td", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.recordCatinTd)))
	mux.Handle("POST /auth/logout", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.logout)))
	mux.Handle("POST /verification/submissions", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.submitVerification)))
	mux.Handle("GET /verification/submissions/me", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.latestVerification)))
	mux.Handle("GET /verification/submissions", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.listVerifications)))
	mux.Handle("GET /verification/submissions/{id}/ktp", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.verificationDocument)))
	mux.Handle("POST /verification/submissions/{id}/review", auth.SessionMiddleware(h.Pool, http.HandlerFunc(h.reviewVerification)))
}

func (h *Handlers) createInitialEpisode(w http.ResponseWriter, r *http.Request) {
	actorID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input struct {
		FacilityID string `json:"facility_id"`
		PatientID  string `json:"patient_id"`
		TypeCode   string `json:"type_code"`
		StartDate  string `json:"start_date"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	startDate, err := time.Parse("2006-01-02", input.StartDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_start_date")
		return
	}
	id, err := clinical.CreateInitialEpisode(r.Context(), h.Pool, actorID, input.FacilityID, input.PatientID, input.TypeCode, startDate)
	if err != nil {
		writeClinicalResult(w, id, err)
		return
	}
	response := map[string]string{"id": id}
	if strings.EqualFold(strings.TrimSpace(input.TypeCode), "ANC") {
		dueDate, _ := clinical.EstimatedDueDate(startDate)
		response["estimated_due_date"] = dueDate.Format("2006-01-02")
	}
	writeJSON(w, http.StatusCreated, response)
}

func (h *Handlers) recordPregnancyOutcome(w http.ResponseWriter, r *http.Request) {
	actorID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input struct {
		FacilityID      string                    `json:"facility_id"`
		MotherPatientID string                    `json:"mother_patient_id"`
		Outcome         clinical.PregnancyOutcome `json:"outcome"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	result, err := clinical.RecordPregnancyOutcome(r.Context(), h.Pool, actorID, input.FacilityID, input.MotherPatientID, r.PathValue("episodeID"), input.Outcome)
	switch {
	case errors.Is(err, clinical.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_pregnancy_outcome")
	case errors.Is(err, clinical.ErrForbidden):
		writeError(w, http.StatusForbidden, "clinical_facility_assignment_required")
	case err != nil:
		writeClinicalDatabaseError(w, err, "pregnancy_outcome_failed", "pregnancy_outcome_conflict")
	default:
		writeJSON(w, http.StatusCreated, result)
	}
}

func (h *Handlers) recordEpisodeDeath(w http.ResponseWriter, r *http.Request) {
	actorID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input struct {
		FacilityID       string `json:"facility_id"`
		SubjectPatientID string `json:"subject_patient_id"`
		OccurredAt       string `json:"occurred_at"`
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
	err = clinical.RecordEpisodeDeath(r.Context(), h.Pool, actorID, input.FacilityID, input.SubjectPatientID, r.PathValue("episodeID"), occurredAt)
	switch {
	case errors.Is(err, clinical.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_death_event")
	case errors.Is(err, clinical.ErrForbidden):
		writeError(w, http.StatusForbidden, "clinical_facility_assignment_required")
	case err != nil:
		writeClinicalDatabaseError(w, err, "death_event_failed", "death_event_conflict")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *Handlers) recordClinicalVisit(w http.ResponseWriter, r *http.Request) {
	actorID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input struct {
		FacilityID string `json:"facility_id"`
		OccurredAt string `json:"occurred_at"`
		ClassCode  string `json:"class_code"`
		ReasonText string `json:"reason_text"`
		Note       string `json:"note"`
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
	result, err := clinical.RecordVisit(r.Context(), h.Pool, clinical.VisitInput{
		FacilityID: input.FacilityID, EpisodeID: r.PathValue("episodeID"), ActorID: actorID,
		OccurredAt: occurredAt, ClassCode: input.ClassCode, ReasonText: input.ReasonText, Note: input.Note,
	})
	switch {
	case errors.Is(err, clinical.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_clinical_visit")
	case errors.Is(err, clinical.ErrForbidden):
		writeError(w, http.StatusForbidden, "clinical_facility_assignment_required")
	case err != nil:
		writeClinicalDatabaseError(w, err, "clinical_visit_failed", "clinical_visit_conflict")
	default:
		writeJSON(w, http.StatusCreated, result)
	}
}

func (h *Handlers) recordCatinScreening(w http.ResponseWriter, r *http.Request) {
	actorID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input struct {
		FacilityID    string `json:"facility_id"`
		ScreenedAt    string `json:"screened_at"`
		TetanusStatus string `json:"tetanus_status"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	screenedAt, err := time.Parse(time.RFC3339, input.ScreenedAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_screened_at")
		return
	}
	result, err := clinical.RecordCatinScreening(r.Context(), h.Pool, actorID, input.FacilityID, r.PathValue("episodeID"), screenedAt, input.TetanusStatus)
	switch {
	case errors.Is(err, clinical.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_catin_screening")
	case errors.Is(err, clinical.ErrForbidden):
		writeError(w, http.StatusForbidden, "clinical_facility_assignment_required")
	case err != nil:
		writeClinicalDatabaseError(w, err, "catin_screening_failed", "catin_screening_conflict")
	default:
		writeJSON(w, http.StatusCreated, result)
	}
}

func (h *Handlers) recordCatinTd(w http.ResponseWriter, r *http.Request) {
	actorID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input struct {
		FacilityID     string `json:"facility_id"`
		VaccineCode    string `json:"vaccine_code"`
		DoseNumber     int    `json:"dose_number"`
		OccurredAt     string `json:"occurred_at"`
		LotNumber      string `json:"lot_number"`
		ExpirationDate string `json:"expiration_date"`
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
		parsed, parseErr := time.Parse("2006-01-02", input.ExpirationDate)
		if parseErr != nil {
			writeError(w, http.StatusBadRequest, "invalid_expiration_date")
			return
		}
		expirationDate = &parsed
	}
	result, err := clinical.RecordCatinTd(r.Context(), h.Pool, actorID, input.FacilityID, r.PathValue("episodeID"), input.VaccineCode, input.DoseNumber, occurredAt, input.LotNumber, expirationDate)
	switch {
	case errors.Is(err, clinical.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_catin_td_dose")
	case errors.Is(err, clinical.ErrForbidden):
		writeError(w, http.StatusForbidden, "clinical_facility_assignment_required")
	case errors.Is(err, clinical.ErrCatinScreeningRequired):
		writeError(w, http.StatusConflict, "catin_tetanus_screening_required")
	case errors.Is(err, clinical.ErrCatinTdComplete):
		writeError(w, http.StatusConflict, "tetanus_status_complete")
	case err != nil:
		writeClinicalDatabaseError(w, err, "catin_td_failed", "catin_td_conflict")
	default:
		writeJSON(w, http.StatusCreated, result)
	}
}

func writeClinicalResult(w http.ResponseWriter, id string, err error) {
	switch {
	case errors.Is(err, clinical.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_request")
	case errors.Is(err, clinical.ErrForbidden):
		writeError(w, http.StatusForbidden, "clinical_facility_assignment_required")
	case err != nil:
		writeClinicalDatabaseError(w, err, "clinical_record_failed", "clinical_record_conflict")
	default:
		writeJSON(w, http.StatusCreated, map[string]string{"id": id})
	}
}

func writeClinicalDatabaseError(w http.ResponseWriter, err error, failureCode, conflictCode string) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23505" || pgErr.Code == "23503" || pgErr.Code == "23514") {
		writeError(w, http.StatusConflict, conflictCode)
		return
	}
	writeError(w, http.StatusInternalServerError, failureCode)
}

func (h *Handlers) exchangeASN(w http.ResponseWriter, r *http.Request) {
	h.exchange(w, r, h.ASNVerifier, "ASN_DIY")
}

func (h *Handlers) exchangeNonASN(w http.ResponseWriter, r *http.Request) {
	h.exchange(w, r, h.NonASNVerifier, "NON_ASN")
}

func (h *Handlers) exchange(w http.ResponseWriter, r *http.Request, verifier *auth.OIDCVerifier, userType string) {
	w.Header().Set("Cache-Control", "no-store")
	if h.Pool == nil || verifier == nil {
		writeError(w, http.StatusServiceUnavailable, "authentication_unavailable")
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed")
		return
	}
	assertion := r.Header.Get("X-User-Assertion")
	identity, err := verifier.User(r.Context(), assertion)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid_assertion")
		return
	}
	fullName := strings.TrimSpace(identity.Name)
	if identity.Subject == "" || fullName == "" {
		writeError(w, http.StatusUnauthorized, "required_identity_claim_missing")
		return
	}
	var userID string
	var query string
	if userType == "ASN_DIY" {
		query = `
		INSERT INTO users (user_type, sso_subject, sso_nip, full_name, email)
		VALUES ('ASN_DIY', $1, NULLIF($2, ''), $3, NULLIF($4, ''))
		ON CONFLICT (sso_subject) DO UPDATE SET
			full_name = EXCLUDED.full_name,
			email = COALESCE(EXCLUDED.email, users.email),
			sso_nip = COALESCE(EXCLUDED.sso_nip, users.sso_nip),
			updated_at = now()
		RETURNING id::text`
		err = h.Pool.QueryRow(r.Context(), query, identity.Subject, identity.NIP, fullName, strings.TrimSpace(identity.Email)).Scan(&userID)
	} else {
		query = `
		INSERT INTO users (user_type, keycloak_subject, full_name, email)
		VALUES ('NON_ASN', $1, $2, NULLIF($3, ''))
		ON CONFLICT (keycloak_subject) DO UPDATE SET
			full_name = EXCLUDED.full_name,
			email = COALESCE(EXCLUDED.email, users.email),
			updated_at = now()
		RETURNING id::text`
		err = h.Pool.QueryRow(r.Context(), query, identity.Subject, fullName, strings.TrimSpace(identity.Email)).Scan(&userID)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "identity_persistence_failed")
		return
	}
	now := time.Now
	if h.Now != nil {
		now = h.Now
	}
	token, expiresAt, err := auth.CreateSession(r.Context(), h.Pool, userID, now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "session_creation_failed")
		return
	}
	secure := os.Getenv("COOKIE_SECURE") != "false"
	http.SetCookie(w, &http.Cookie{
		Name: auth.SessionCookieName, Value: token, Path: "/", Expires: expiresAt,
		MaxAge: int(expiresAt.Sub(now()).Seconds()), HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) me(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var profile struct {
		ID                 string `json:"id"`
		UserType           string `json:"user_type"`
		FullName           string `json:"full_name"`
		Email              string `json:"email"`
		VerificationStatus string `json:"verification_status"`
	}
	err := h.Pool.QueryRow(r.Context(), `SELECT id::text, user_type, full_name, COALESCE(email, ''), verification_status FROM users WHERE id = $1::uuid`, userID).Scan(&profile.ID, &profile.UserType, &profile.FullName, &profile.Email, &profile.VerificationStatus)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var roles []struct {
		RoleCode   string `json:"role_code"`
		RegionID   string `json:"region_id,omitempty"`
		FacilityID string `json:"facility_id,omitempty"`
	}
	rows, err := h.Pool.Query(r.Context(), `SELECT role_code, COALESCE(scope_region_id::text, ''), COALESCE(scope_facility_id::text, '') FROM user_role_assignments WHERE user_id = $1::uuid AND is_active ORDER BY role_code`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "profile_lookup_failed")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var role struct {
			RoleCode   string `json:"role_code"`
			RegionID   string `json:"region_id,omitempty"`
			FacilityID string `json:"facility_id,omitempty"`
		}
		if err := rows.Scan(&role.RoleCode, &role.RegionID, &role.FacilityID); err != nil {
			writeError(w, http.StatusInternalServerError, "profile_lookup_failed")
			return
		}
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "profile_lookup_failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": profile, "roles": roles})
}

func (h *Handlers) assignRole(w http.ResponseWriter, r *http.Request) {
	actorID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input struct {
		TargetUserID string `json:"target_user_id"`
		RoleCode     string `json:"role_code"`
		RegionID     string `json:"region_id"`
		FacilityID   string `json:"facility_id"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	err := iam.AssignRole(r.Context(), h.Pool, actorID, input.TargetUserID, input.RoleCode, input.RegionID, input.FacilityID)
	switch {
	case errors.Is(err, iam.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, iam.ErrIneligible):
		writeError(w, http.StatusUnprocessableEntity, "target_not_eligible")
	case errors.Is(err, iam.ErrInvalidScope):
		writeError(w, http.StatusBadRequest, "invalid_scope")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "role_assignment_failed")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *Handlers) logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(auth.SessionCookieName)
	if err == nil {
		if err := auth.RevokeSession(r.Context(), h.Pool, cookie.Value); err != nil {
			writeError(w, http.StatusInternalServerError, "logout_failed")
			return
		}
	}
	secure := os.Getenv("COOKIE_SECURE") != "false"
	http.SetCookie(w, &http.Cookie{Name: auth.SessionCookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("request body is required")
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request must contain a single JSON object")
	}
	return nil
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
