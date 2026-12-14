package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/AmirulJusticia0507/jogjakia/backend/internal/auth"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	errReferenceInvalid   = errors.New("invalid reference input")
	errReferenceForbidden = errors.New("reference write forbidden")
	errReferenceNotFound  = errors.New("reference not found")
)

func writeReferenceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errReferenceInvalid):
		writeReferenceErrorStatus(w, http.StatusBadRequest, "invalid_reference_request")
	case errors.Is(err, errReferenceForbidden):
		writeReferenceErrorStatus(w, http.StatusForbidden, "reference_scope_forbidden")
	case errors.Is(err, errReferenceNotFound), errors.Is(err, pgx.ErrNoRows):
		writeReferenceErrorStatus(w, http.StatusNotFound, "reference_not_found")
	default:
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && (pgErr.Code == "23503" || pgErr.Code == "23505" || pgErr.Code == "23514") {
			writeReferenceErrorStatus(w, http.StatusConflict, "reference_conflict")
			return
		}
		writeReferenceErrorStatus(w, http.StatusInternalServerError, "reference_operation_failed")
	}
}

func writeReferenceErrorStatus(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]any{"status": status, "message": code, "error": code})
}

func referenceActor(r *http.Request) (string, bool) {
	return auth.UserID(r.Context())
}

func requireDIY(ctx context.Context, tx pgx.Tx, actorID string) error {
	var allowed bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM user_role_assignments
			WHERE user_id = $1::uuid AND role_code = 'kia.diy'
			  AND is_active AND scope_region_id IS NULL AND scope_facility_id IS NULL
		)`, actorID).Scan(&allowed)
	if err != nil {
		return fmt.Errorf("check DIY reference role: %w", err)
	}
	if !allowed {
		return errReferenceForbidden
	}
	return nil
}

func requireRegionManager(ctx context.Context, tx pgx.Tx, actorID, regionID string) error {
	var allowed bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM user_role_assignments
			WHERE user_id = $1::uuid AND is_active AND (
				(role_code = 'kia.diy' AND scope_region_id IS NULL AND scope_facility_id IS NULL)
				OR (role_code = 'kia.kabkota' AND scope_region_id = $2::uuid AND scope_facility_id IS NULL)
			)
		)`, actorID, regionID).Scan(&allowed)
	if err != nil {
		return fmt.Errorf("check region reference role: %w", err)
	}
	if !allowed {
		return errReferenceForbidden
	}
	return nil
}

func requireFacilityManager(ctx context.Context, tx pgx.Tx, actorID, regionID, facilityID string) error {
	var allowed bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM user_role_assignments
			WHERE user_id = $1::uuid AND is_active AND (
				(role_code = 'kia.diy' AND scope_region_id IS NULL AND scope_facility_id IS NULL)
				OR (role_code = 'kia.kabkota' AND scope_region_id = $2::uuid AND scope_facility_id IS NULL)
				OR (role_code = 'kia.faskes' AND scope_facility_id = $3::uuid AND scope_region_id IS NULL)
			)
		)`, actorID, regionID, facilityID).Scan(&allowed)
	if err != nil {
		return fmt.Errorf("check facility reference role: %w", err)
	}
	if !allowed {
		return errReferenceForbidden
	}
	return nil
}

func regionForVillage(ctx context.Context, tx pgx.Tx, villageCode string) (string, error) {
	var regionID string
	err := tx.QueryRow(ctx, `
		WITH RECURSIVE ancestors AS (
			SELECT kode, parent_kode, level FROM wilayah WHERE kode = $1 AND level = 'DESA_KELURAHAN'
			UNION ALL
			SELECT parent.kode, parent.parent_kode, parent.level
			FROM wilayah parent JOIN ancestors child ON parent.kode = child.parent_kode
		)
		SELECT r.id::text FROM ancestors a JOIN regions r ON r.code = a.kode AND r.level = 'KABKOTA'
		LIMIT 1`, villageCode).Scan(&regionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errReferenceNotFound
	}
	if err != nil {
		return "", fmt.Errorf("resolve village district: %w", err)
	}
	return regionID, nil
}

func regionByCode(ctx context.Context, tx pgx.Tx, code string) (string, error) {
	var regionID string
	err := tx.QueryRow(ctx, `SELECT id::text FROM regions WHERE code = $1 AND level = 'KABKOTA'`, code).Scan(&regionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errReferenceNotFound
	}
	if err != nil {
		return "", fmt.Errorf("resolve kabupaten/kota: %w", err)
	}
	return regionID, nil
}

func regionForFacility(ctx context.Context, tx pgx.Tx, facilityID string) (string, error) {
	var regionID string
	err := tx.QueryRow(ctx, `SELECT region_id::text FROM facilities WHERE id = $1::uuid`, facilityID).Scan(&regionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errReferenceNotFound
	}
	if err != nil {
		return "", fmt.Errorf("resolve facility region: %w", err)
	}
	return regionID, nil
}

type dusunPayload struct {
	DesaKode string `json:"desa_kode"`
	Nama     string `json:"nama"`
	Jenis    string `json:"jenis"`
	Aktif    *bool  `json:"aktif"`
}

func (h *Handlers) createDusun(w http.ResponseWriter, r *http.Request) {
	actorID, ok := referenceActor(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input dusunPayload
	if err := decodeJSON(w, r, &input); err != nil {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	input.DesaKode, input.Nama, input.Jenis = strings.TrimSpace(input.DesaKode), strings.TrimSpace(input.Nama), strings.TrimSpace(input.Jenis)
	if len(input.DesaKode) != 10 || input.Nama == "" || !validDigits(input.DesaKode) {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	if input.Jenis == "" {
		input.Jenis = "padukuhan"
	}
	if input.Jenis != "padukuhan" && input.Jenis != "kampung" {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	aktif := true
	if input.Aktif != nil {
		aktif = *input.Aktif
	}
	tx, err := h.Pool.Begin(r.Context())
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	// Lock the village row so concurrent inserts cannot allocate the same code.
	var village string
	if err := tx.QueryRow(r.Context(), `SELECT kode FROM wilayah WHERE kode = $1 AND level = 'DESA_KELURAHAN' FOR UPDATE`, input.DesaKode).Scan(&village); errors.Is(err, pgx.ErrNoRows) {
		writeReferenceError(w, errReferenceNotFound)
		return
	} else if err != nil {
		writeReferenceError(w, err)
		return
	}
	regionID, err := regionForVillage(r.Context(), tx, village)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := requireRegionManager(r.Context(), tx, actorID, regionID); err != nil {
		writeReferenceError(w, err)
		return
	}
	var next int
	if err := tx.QueryRow(r.Context(), `SELECT COALESCE(MAX(substring(kode FROM 11 FOR 3)::integer), 0) + 1 FROM dusun WHERE village_code = $1`, village).Scan(&next); err != nil {
		writeReferenceError(w, err)
		return
	}
	if next > 999 {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	code := village + fmt.Sprintf("%03d", next)
	var item dusunItem
	err = tx.QueryRow(r.Context(), `
		INSERT INTO dusun (kode, nama, village_code, jenis, source, aktif, updated_at)
		VALUES ($1, $2, $3, $4, 'local', $5, now())
		RETURNING kode, village_code, nama, jenis, source, aktif, created_at, updated_at`,
		code, input.Nama, village, input.Jenis, aktif).Scan(&item.Kode, &item.DesaKode, &item.Nama, &item.Jenis, &item.Source, &item.Aktif, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeReferenceError(w, err)
		return
	}
	writeReferenceResult(w, http.StatusCreated, item)
}

func (h *Handlers) updateDusun(w http.ResponseWriter, r *http.Request) {
	actorID, ok := referenceActor(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	code := strings.TrimSpace(r.PathValue("kode"))
	var input dusunPayload
	if !validDigits(code) || len(code) != 13 || decodeJSON(w, r, &input) != nil {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	input.Nama, input.DesaKode, input.Jenis = strings.TrimSpace(input.Nama), strings.TrimSpace(input.DesaKode), strings.TrimSpace(input.Jenis)
	tx, err := h.Pool.Begin(r.Context())
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var oldVillage string
	err = tx.QueryRow(r.Context(), `SELECT village_code FROM dusun WHERE kode = $1 FOR UPDATE`, code).Scan(&oldVillage)
	if errors.Is(err, pgx.ErrNoRows) {
		writeReferenceError(w, errReferenceNotFound)
		return
	}
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if input.DesaKode != "" && input.DesaKode != oldVillage {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	if input.Nama == "" {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	if input.Jenis == "" {
		input.Jenis = "padukuhan"
	}
	if input.Jenis != "padukuhan" && input.Jenis != "kampung" {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	regionID, err := regionForVillage(r.Context(), tx, oldVillage)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := requireRegionManager(r.Context(), tx, actorID, regionID); err != nil {
		writeReferenceError(w, err)
		return
	}
	aktif := true
	if input.Aktif != nil {
		aktif = *input.Aktif
	}
	var item dusunItem
	err = tx.QueryRow(r.Context(), `
		UPDATE dusun SET nama = $2, jenis = $3, aktif = $4, updated_at = now()
		WHERE kode = $1 RETURNING kode, village_code, nama, jenis, source, aktif, created_at, updated_at`,
		code, input.Nama, input.Jenis, aktif).Scan(&item.Kode, &item.DesaKode, &item.Nama, &item.Jenis, &item.Source, &item.Aktif, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeReferenceError(w, err)
		return
	}
	writeReferenceResult(w, http.StatusOK, item)
}

func validDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func (h *Handlers) setWilayahKerja(w http.ResponseWriter, r *http.Request) {
	actorID, ok := referenceActor(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	desa := strings.TrimSpace(r.PathValue("desaKode"))
	var input struct {
		FaskesID string `json:"faskes_id"`
	}
	if desa == "" || decodeJSON(w, r, &input) != nil || !validUUID(input.FaskesID) {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	tx, err := h.Pool.Begin(r.Context())
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	regionID, err := regionForVillage(r.Context(), tx, desa)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	facilityRegion, err := regionForFacility(r.Context(), tx, input.FaskesID)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if facilityRegion != regionID {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	if err := requireRegionManager(r.Context(), tx, actorID, regionID); err != nil {
		writeReferenceError(w, err)
		return
	}
	var item wilayahKerjaItem
	err = tx.QueryRow(r.Context(), `
		INSERT INTO wilayah_kerja (desa_kode, faskes_id, source, updated_by_user_id, updated_at)
		VALUES ($1, $2::uuid, 'local', $3::uuid, now())
		ON CONFLICT (desa_kode) DO UPDATE SET faskes_id = EXCLUDED.faskes_id,
			source = 'local', updated_by_user_id = EXCLUDED.updated_by_user_id, updated_by_name = NULL, updated_at = now()
		RETURNING desa_kode, faskes_id::text, source, created_at, updated_at, updated_by_user_id::text, updated_by_name`,
		desa, input.FaskesID, actorID).Scan(&item.DesaKode, &item.FaskesID, &item.Source, &item.CreatedAt, &item.UpdatedAt, &item.UpdatedByUserID, &item.UpdatedByName)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeReferenceError(w, err)
		return
	}
	writeReferenceResult(w, http.StatusOK, item)
}

func (h *Handlers) deleteWilayahKerja(w http.ResponseWriter, r *http.Request) {
	actorID, ok := referenceActor(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	desa := strings.TrimSpace(r.PathValue("desaKode"))
	tx, err := h.Pool.Begin(r.Context())
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	regionID, err := regionForVillage(r.Context(), tx, desa)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := requireRegionManager(r.Context(), tx, actorID, regionID); err != nil {
		writeReferenceError(w, err)
		return
	}
	result, err := tx.Exec(r.Context(), `DELETE FROM wilayah_kerja WHERE desa_kode = $1`, desa)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if result.RowsAffected() == 0 {
		writeReferenceError(w, errReferenceNotFound)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeReferenceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) updateVaksin(w http.ResponseWriter, r *http.Request) {
	actorID, ok := referenceActor(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	kfaCode := strings.TrimSpace(r.PathValue("kfaCode"))
	var input struct {
		Dipakai *bool `json:"dipakai"`
	}
	if kfaCode == "" || decodeJSON(w, r, &input) != nil || input.Dipakai == nil {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	tx, err := h.Pool.Begin(r.Context())
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	if err := requireDIY(r.Context(), tx, actorID); err != nil {
		writeReferenceError(w, err)
		return
	}
	var item vaksinItem
	err = tx.QueryRow(r.Context(), `
		UPDATE ref_vaksin SET dipakai = $2 WHERE kfa_code = $1
		RETURNING kfa_code, display, COALESCE(vaccine_group, ''), active, dipakai`, kfaCode, *input.Dipakai).
		Scan(&item.KFACode, &item.Nama, &item.VaccineGroup, &item.KFAActive, &item.Dipakai)
	if errors.Is(err, pgx.ErrNoRows) {
		writeReferenceError(w, errReferenceNotFound)
		return
	}
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeReferenceError(w, err)
		return
	}
	writeReferenceResult(w, http.StatusOK, item)
}
