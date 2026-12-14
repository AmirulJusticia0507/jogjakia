package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

type posyanduPayload struct {
	Nama      string `json:"nama"`
	DesaKode  string `json:"desa_kode"`
	DusunKode string `json:"dusun_kode"`
	FaskesID  string `json:"faskes_id"`
	LegacyID  string `json:"legacy_id"`
	Aktif     *bool  `json:"aktif"`
}

func validatePosyandu(ctx context.Context, tx pgx.Tx, input posyanduPayload) (string, error) {
	input.Nama = strings.TrimSpace(input.Nama)
	input.DesaKode = strings.TrimSpace(input.DesaKode)
	input.DusunKode = strings.TrimSpace(input.DusunKode)
	input.FaskesID = strings.TrimSpace(input.FaskesID)
	if input.Nama == "" || input.DesaKode == "" || !validUUID(input.FaskesID) {
		return "", errReferenceInvalid
	}
	regionID, err := regionForVillage(ctx, tx, input.DesaKode)
	if err != nil {
		return "", err
	}
	facilityRegion, err := regionForFacility(ctx, tx, input.FaskesID)
	if err != nil {
		return "", err
	}
	if facilityRegion != regionID {
		return "", errReferenceInvalid
	}
	var active bool
	if err := tx.QueryRow(ctx, `SELECT is_active FROM facilities WHERE id = $1::uuid`, input.FaskesID).Scan(&active); err != nil {
		return "", err
	}
	if !active {
		return "", errReferenceInvalid
	}
	if input.DusunKode != "" {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM dusun WHERE kode = $1 AND village_code = $2 AND aktif)`, input.DusunKode, input.DesaKode).Scan(&exists); err != nil {
			return "", fmt.Errorf("validate Posyandu dusun: %w", err)
		}
		if !exists {
			return "", errReferenceInvalid
		}
	}
	return regionID, nil
}

func scanPosyandu(row pgx.Row) (posyanduItem, error) {
	var item posyanduItem
	err := row.Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt, &item.Nama, &item.DesaKode, &item.DusunKode,
		&item.FaskesID, &item.Aktif, &item.Source, &item.LegacyID, &item.UpdatedByUserID, &item.UpdatedByName)
	return item, err
}

const posyanduReturning = `id::text, created_at, updated_at, name, village_code, dusun_code,
	managing_facility_id::text, (status = 'active'), source, legacy_id, updated_by_user_id::text, updated_by_name`

const posyanduReturningP = `p.id::text, p.created_at, p.updated_at, p.name, p.village_code, p.dusun_code,
	p.managing_facility_id::text, (p.status = 'active'), p.source, p.legacy_id,
	p.updated_by_user_id::text, p.updated_by_name`

func (h *Handlers) createPosyandu(w http.ResponseWriter, r *http.Request) {
	actorID, ok := referenceActor(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input posyanduPayload
	if decodeJSON(w, r, &input) != nil {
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
	regionID, err := validatePosyandu(r.Context(), tx, input)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := requireFacilityManager(r.Context(), tx, actorID, regionID, strings.TrimSpace(input.FaskesID)); err != nil {
		writeReferenceError(w, err)
		return
	}
	item, err := scanPosyandu(tx.QueryRow(r.Context(), `
		INSERT INTO posyandu (code, name, managing_facility_id, village_code, dusun_code, status,
			source, legacy_id, updated_by_user_id, updated_by_name)
		SELECT NULL, $1, $2::uuid, $3, NULLIF($4, ''), CASE WHEN $5 THEN 'active' ELSE 'inactive' END,
			'local', NULLIF($6, ''), u.id, u.full_name FROM users u WHERE u.id = $7::uuid
		RETURNING `+posyanduReturning,
		strings.TrimSpace(input.Nama), strings.TrimSpace(input.FaskesID), strings.TrimSpace(input.DesaKode),
		strings.TrimSpace(input.DusunKode), aktif, strings.TrimSpace(input.LegacyID), actorID))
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

func (h *Handlers) updatePosyandu(w http.ResponseWriter, r *http.Request) {
	actorID, ok := referenceActor(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var input posyanduPayload
	if !validUUID(id) || decodeJSON(w, r, &input) != nil {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	tx, err := h.Pool.Begin(r.Context())
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var oldFacility, oldRegion string
	err = tx.QueryRow(r.Context(), `
		SELECT p.managing_facility_id::text, f.region_id::text
		FROM posyandu p JOIN facilities f ON f.id = p.managing_facility_id
		WHERE p.id = $1::uuid AND p.deleted_at IS NULL FOR UPDATE OF p`, id).Scan(&oldFacility, &oldRegion)
	if errors.Is(err, pgx.ErrNoRows) {
		writeReferenceError(w, errReferenceNotFound)
		return
	}
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	newRegion, err := validatePosyandu(r.Context(), tx, input)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := requireFacilityManager(r.Context(), tx, actorID, oldRegion, oldFacility); err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := requireFacilityManager(r.Context(), tx, actorID, newRegion, strings.TrimSpace(input.FaskesID)); err != nil {
		writeReferenceError(w, err)
		return
	}
	aktifArg := any(nil)
	if input.Aktif != nil {
		aktifArg = *input.Aktif
	}
	item, err := scanPosyandu(tx.QueryRow(r.Context(), `
		UPDATE posyandu p SET name = $2, village_code = $3, dusun_code = NULLIF($4, ''),
			managing_facility_id = $5::uuid, status = CASE WHEN COALESCE($6, p.status = 'active') THEN 'active' ELSE 'inactive' END,
			legacy_id = COALESCE(NULLIF($7, ''), p.legacy_id), source = 'local',
			updated_by_user_id = u.id, updated_by_name = u.full_name, updated_at = now()
		FROM users u WHERE p.id = $1::uuid AND p.deleted_at IS NULL AND u.id = $8::uuid
		RETURNING `+posyanduReturningP,
		id, strings.TrimSpace(input.Nama), strings.TrimSpace(input.DesaKode), strings.TrimSpace(input.DusunKode),
		strings.TrimSpace(input.FaskesID), aktifArg, strings.TrimSpace(input.LegacyID), actorID))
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

func (h *Handlers) deletePosyandu(w http.ResponseWriter, r *http.Request) {
	actorID, ok := referenceActor(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if !validUUID(id) {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	tx, err := h.Pool.Begin(r.Context())
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	var facilityID, regionID string
	err = tx.QueryRow(r.Context(), `
		SELECT p.managing_facility_id::text, f.region_id::text
		FROM posyandu p JOIN facilities f ON f.id = p.managing_facility_id
		WHERE p.id = $1::uuid AND p.deleted_at IS NULL FOR UPDATE OF p`, id).Scan(&facilityID, &regionID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeReferenceError(w, errReferenceNotFound)
		return
	}
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := requireFacilityManager(r.Context(), tx, actorID, regionID, facilityID); err != nil {
		writeReferenceError(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `
		UPDATE posyandu p SET status = 'inactive', deleted_at = now(), updated_at = now(),
			updated_by_user_id = u.id, updated_by_name = u.full_name
		FROM users u WHERE p.id = $1::uuid AND u.id = $2::uuid`, id, actorID)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeReferenceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
