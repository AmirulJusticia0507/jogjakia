package api

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/AmirulJusticia0507/jogjakia/backend/internal/auth"
	"github.com/AmirulJusticia0507/jogjakia/backend/internal/verification"
)

func (h *Handlers) submitVerification(w http.ResponseWriter, r *http.Request) {
	if h.Verification == nil {
		writeError(w, http.StatusServiceUnavailable, "verification_unavailable")
		return
	}
	userID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, verification.MaxDocumentBytes+(1<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	file, _, err := r.FormFile("ktp")
	if err != nil {
		writeError(w, http.StatusBadRequest, "ktp_document_required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, verification.MaxDocumentBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "ktp_document_unreadable")
		return
	}
	if len(data) > verification.MaxDocumentBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "ktp_document_too_large")
		return
	}

	submission, err := h.Verification.Submit(r.Context(), verification.SubmitInput{
		UserID:               userID,
		NIK:                  r.FormValue("nik"),
		FullName:             r.FormValue("full_name"),
		PhoneNumber:          r.FormValue("phone_number"),
		ResidenceVillageCode: r.FormValue("residence_village_code"),
		KTP:                  data,
	})
	if err != nil {
		writeVerificationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, submission)
}

func (h *Handlers) latestVerification(w http.ResponseWriter, r *http.Request) {
	if h.Verification == nil {
		writeError(w, http.StatusServiceUnavailable, "verification_unavailable")
		return
	}
	userID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	submission, err := h.Verification.LatestForUser(r.Context(), userID)
	if err != nil {
		writeVerificationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, submission)
}

func (h *Handlers) listVerifications(w http.ResponseWriter, r *http.Request) {
	if h.Verification == nil {
		writeError(w, http.StatusServiceUnavailable, "verification_unavailable")
		return
	}
	reviewerID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 100 {
			writeError(w, http.StatusBadRequest, "invalid_limit")
			return
		}
		limit = parsed
	}
	submissions, err := h.Verification.List(r.Context(), reviewerID, r.URL.Query().Get("status"), limit)
	if err != nil {
		writeVerificationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"submissions": submissions})
}

func (h *Handlers) reviewVerification(w http.ResponseWriter, r *http.Request) {
	if h.Verification == nil {
		writeError(w, http.StatusServiceUnavailable, "verification_unavailable")
		return
	}
	reviewerID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input struct {
		Decision        string `json:"decision"`
		DTSENRegistered *bool  `json:"dtsen_registered"`
		DIYResident     *bool  `json:"diy_resident"`
		Note            string `json:"note"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}
	if input.Decision == verification.SubmissionStatusApproved && (input.DTSENRegistered == nil || input.DIYResident == nil) {
		writeError(w, http.StatusBadRequest, "verification_dimensions_required")
		return
	}
	decision := verification.ReviewDecision{Decision: input.Decision, Note: input.Note}
	if input.DTSENRegistered != nil {
		decision.DTSENRegistered = *input.DTSENRegistered
	}
	if input.DIYResident != nil {
		decision.DIYResident = *input.DIYResident
	}
	result, err := h.Verification.Review(r.Context(), reviewerID, r.PathValue("id"), decision)
	if err != nil {
		writeVerificationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handlers) verificationDocument(w http.ResponseWriter, r *http.Request) {
	if h.Verification == nil {
		writeError(w, http.StatusServiceUnavailable, "verification_unavailable")
		return
	}
	actorID, ok := auth.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	reader, mediaType, err := h.Verification.OpenDocument(r.Context(), actorID, r.PathValue("id"))
	if err != nil {
		writeVerificationError(w, err)
		return
	}
	defer reader.Close()
	w.Header().Set("Content-Type", mediaType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+verificationDocumentName(mediaType)+`"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, reader)
}

func writeVerificationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, verification.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input")
	case errors.Is(err, verification.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, verification.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found")
	case errors.Is(err, verification.ErrAlreadyPending):
		writeError(w, http.StatusConflict, "already_pending")
	case errors.Is(err, verification.ErrNotPending):
		writeError(w, http.StatusConflict, "not_pending")
	case errors.Is(err, verification.ErrConflict):
		writeError(w, http.StatusConflict, "conflict")
	case errors.Is(err, verification.ErrDocumentTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "ktp_document_too_large")
	case errors.Is(err, verification.ErrUnsupportedDocument):
		writeError(w, http.StatusUnsupportedMediaType, "ktp_document_type_not_supported")
	default:
		writeError(w, http.StatusInternalServerError, "verification_failed")
	}
}

func verificationDocumentName(mediaType string) string {
	switch mediaType {
	case "image/png":
		return "ktp.png"
	case "application/pdf":
		return "ktp.pdf"
	default:
		return "ktp.jpg"
	}
}
