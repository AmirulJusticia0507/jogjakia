package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

type faskesPayload struct {
	KodeSATUSEHAT string   `json:"kode_satusehat"`
	KodeSarana    string   `json:"kode_sarana"`
	Nama          string   `json:"nama"`
	JenisKode     string   `json:"jenis_kode"`
	JenisNama     string   `json:"jenis_nama"`
	SubjenisKode  string   `json:"subjenis_kode"`
	SubjenisNama  string   `json:"subjenis_nama"`
	Alamat        string   `json:"alamat"`
	Telp          string   `json:"telp"`
	Email         string   `json:"email"`
	DesaKode      string   `json:"desa_kode"`
	KecamatanKode string   `json:"kecamatan_kode"`
	KabKotaKode   string   `json:"kab_kota_kode"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
	Aktif         *bool    `json:"aktif"`
	LegacyKodeSar string   `json:"legacy_kode_sar"`
}

func faskesRegion(ctx context.Context, tx pgx.Tx, input faskesPayload) (string, error) {
	var regionID string
	if strings.TrimSpace(input.DesaKode) != "" {
		var err error
		regionID, err = regionForVillage(ctx, tx, strings.TrimSpace(input.DesaKode))
		if err != nil {
			return "", err
		}
	}
	if strings.TrimSpace(input.KabKotaKode) != "" {
		byCode, err := regionByCode(ctx, tx, strings.TrimSpace(input.KabKotaKode))
		if err != nil {
			return "", err
		}
		if regionID != "" && regionID != byCode {
			return "", errReferenceInvalid
		}
		regionID = byCode
	}
	if regionID == "" {
		return "", errReferenceInvalid
	}
	return regionID, nil
}

func (h *Handlers) createFaskes(w http.ResponseWriter, r *http.Request) {
	actorID, ok := referenceActor(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input faskesPayload
	if err := decodeJSON(w, r, &input); err != nil {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	input.Nama, input.JenisKode = strings.TrimSpace(input.Nama), strings.TrimSpace(input.JenisKode)
	if input.Nama == "" || input.JenisKode == "" {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	if input.JenisNama == "" {
		input.JenisNama = input.JenisKode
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
	regionID, err := faskesRegion(r.Context(), tx, input)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := requireRegionManager(r.Context(), tx, actorID, regionID); err != nil {
		writeReferenceError(w, err)
		return
	}
	var id string
	err = tx.QueryRow(r.Context(), `
		INSERT INTO facilities (
			code, name, facility_type, jenis_nama, region_id, address, is_active,
			satusehat_code, subjenis_kode, subjenis_nama, phone, email, village_code,
			district_code, latitude, longitude, source, legacy_kode_sar, updated_at
		) VALUES (
			NULLIF($1, ''), $2, $3, $4, $5::uuid, NULLIF($6, ''), $7,
			NULLIF($8, ''), NULLIF($9, ''), NULLIF($10, ''), NULLIF($11, ''), NULLIF($12, ''),
			NULLIF($13, ''), NULLIF($14, ''), $15, $16, 'local', NULLIF($17, ''), now()
		) RETURNING id::text`,
		strings.TrimSpace(input.KodeSarana), input.Nama, input.JenisKode, input.JenisNama, regionID,
		strings.TrimSpace(input.Alamat), aktif, strings.TrimSpace(input.KodeSATUSEHAT), strings.TrimSpace(input.SubjenisKode),
		strings.TrimSpace(input.SubjenisNama), strings.TrimSpace(input.Telp), strings.TrimSpace(input.Email),
		strings.TrimSpace(input.DesaKode), strings.TrimSpace(input.KecamatanKode), input.Latitude, input.Longitude,
		strings.TrimSpace(input.LegacyKodeSar)).Scan(&id)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeReferenceError(w, err)
		return
	}
	items, err := h.queryFaskes(r, "f.id = $1::uuid", []any{id}, referencePage{number: 1, size: 1})
	if err != nil || len(items) == 0 {
		if err == nil {
			err = errReferenceNotFound
		}
		writeReferenceError(w, err)
		return
	}
	writeReferenceResult(w, http.StatusCreated, items[0])
}

func (h *Handlers) updateFaskes(w http.ResponseWriter, r *http.Request) {
	actorID, ok := referenceActor(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	var input faskesPayload
	if !validUUID(id) || decodeJSON(w, r, &input) != nil {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	input.Nama, input.JenisKode = strings.TrimSpace(input.Nama), strings.TrimSpace(input.JenisKode)
	if input.Nama == "" || input.JenisKode == "" {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	tx, err := h.Pool.Begin(r.Context())
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	oldRegion, err := regionForFacility(r.Context(), tx, id)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	newRegion := oldRegion
	if strings.TrimSpace(input.DesaKode) != "" || strings.TrimSpace(input.KabKotaKode) != "" {
		newRegion, err = faskesRegion(r.Context(), tx, input)
		if err != nil {
			writeReferenceError(w, err)
			return
		}
	}
	if err := requireRegionManager(r.Context(), tx, actorID, oldRegion); err != nil {
		writeReferenceError(w, err)
		return
	}
	if newRegion != oldRegion {
		if err := requireRegionManager(r.Context(), tx, actorID, newRegion); err != nil {
			writeReferenceError(w, err)
			return
		}
	}
	aktifArg := any(nil)
	if input.Aktif != nil {
		aktifArg = *input.Aktif
	}
	_, err = tx.Exec(r.Context(), `
		UPDATE facilities SET code = COALESCE(NULLIF($2, ''), code),
			name = $3, facility_type = $4, jenis_nama = COALESCE(NULLIF($5, ''), $4),
			region_id = $6::uuid, address = NULLIF($7, ''),
			is_active = COALESCE($8, is_active), satusehat_code = NULLIF($9, ''),
			subjenis_kode = NULLIF($10, ''), subjenis_nama = NULLIF($11, ''),
			phone = NULLIF($12, ''), email = NULLIF($13, ''),
			village_code = COALESCE(NULLIF($14, ''), village_code), district_code = NULLIF($15, ''),
			latitude = $16, longitude = $17, legacy_kode_sar = NULLIF($18, ''), updated_at = now()
		WHERE id = $1::uuid`,
		id, strings.TrimSpace(input.KodeSarana), input.Nama, input.JenisKode, strings.TrimSpace(input.JenisNama),
		newRegion, strings.TrimSpace(input.Alamat), aktifArg, strings.TrimSpace(input.KodeSATUSEHAT),
		strings.TrimSpace(input.SubjenisKode), strings.TrimSpace(input.SubjenisNama), strings.TrimSpace(input.Telp),
		strings.TrimSpace(input.Email), strings.TrimSpace(input.DesaKode), strings.TrimSpace(input.KecamatanKode),
		input.Latitude, input.Longitude, strings.TrimSpace(input.LegacyKodeSar))
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		writeReferenceError(w, err)
		return
	}
	items, err := h.queryFaskes(r, "f.id = $1::uuid", []any{id}, referencePage{number: 1, size: 1})
	if err != nil || len(items) == 0 {
		if err == nil {
			err = errReferenceNotFound
		}
		writeReferenceError(w, err)
		return
	}
	writeReferenceResult(w, http.StatusOK, items[0])
}
