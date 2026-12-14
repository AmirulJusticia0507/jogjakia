package api

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type referencePage struct {
	number int
	size   int
	offset int
}

type referencePageMeta struct {
	Page      referencePageInfo `json:"page"`
	TotalPage int               `json:"total_page"`
	Total     int               `json:"total"`
	Filters   map[string]string `json:"filters,omitempty"`
}

type referencePageInfo struct {
	Number int `json:"number"`
	Size   int `json:"size"`
}

type referenceResponse struct {
	Status  int                `json:"status"`
	Message string             `json:"message"`
	Data    any                `json:"data,omitempty"`
	Meta    *referencePageMeta `json:"meta,omitempty"`
}

type wilayahItem struct {
	Kode       string     `json:"kode"`
	Nama       string     `json:"nama"`
	Level      string     `json:"level"`
	IndukKode  *string    `json:"induk_kode"`
	KodeBPS    *string    `json:"kode_bps,omitempty"`
	SyncedAt   *time.Time `json:"synced_at"`
	SyncSource string     `json:"sync_source"`
}

type faskesItem struct {
	ID               string     `json:"id"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	KodeSATUSEHAT    *string    `json:"kode_satusehat"`
	KodeSarana       *string    `json:"kode_sarana"`
	Nama             string     `json:"nama"`
	JenisKode        string     `json:"jenis_kode"`
	JenisNama        string     `json:"jenis_nama"`
	SubjenisKode     *string    `json:"subjenis_kode"`
	SubjenisNama     *string    `json:"subjenis_nama"`
	Alamat           *string    `json:"alamat"`
	Telp             *string    `json:"telp"`
	Email            *string    `json:"email"`
	DesaKode         *string    `json:"desa_kode"`
	KecamatanKode    *string    `json:"kecamatan_kode"`
	KabKotaKode      string     `json:"kab_kota_kode"`
	Latitude         *float64   `json:"latitude"`
	Longitude        *float64   `json:"longitude"`
	Aktif            bool       `json:"aktif"`
	Source           string     `json:"source"`
	SyncedAt         *time.Time `json:"synced_at"`
	LegacyKodeSarana *string    `json:"legacy_kode_sar"`
}

type dusunItem struct {
	Kode      string    `json:"kode"`
	DesaKode  string    `json:"desa_kode"`
	Nama      string    `json:"nama"`
	Jenis     string    `json:"jenis"`
	Source    string    `json:"source"`
	Aktif     bool      `json:"aktif"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type posyanduItem struct {
	ID              string    `json:"id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	Nama            string    `json:"nama"`
	DesaKode        *string   `json:"desa_kode"`
	DusunKode       *string   `json:"dusun_kode"`
	FaskesID        string    `json:"faskes_id"`
	Aktif           bool      `json:"aktif"`
	Source          string    `json:"source"`
	LegacyID        *string   `json:"legacy_id"`
	UpdatedByUserID *string   `json:"updated_by_user_id"`
	UpdatedByName   *string   `json:"updated_by_name"`
}

type profesiItem struct {
	Kode     string `json:"kode"`
	Nama     string `json:"nama"`
	Kelompok string `json:"kelompok"`
	Urutan   int    `json:"urutan"`
	Aktif    bool   `json:"aktif"`
}

type vaksinItem struct {
	KFACode      string `json:"kfa_code"`
	Nama         string `json:"nama"`
	VaccineGroup string `json:"kelompok"`
	KFAActive    bool   `json:"kfa_active"`
	Dipakai      bool   `json:"dipakai"`
}

type wilayahKerjaItem struct {
	DesaKode        string    `json:"desa_kode"`
	FaskesID        string    `json:"faskes_id"`
	Source          string    `json:"source"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	UpdatedByUserID *string   `json:"updated_by_user_id"`
	UpdatedByName   *string   `json:"updated_by_name"`
}

func parseReferencePage(r *http.Request) (referencePage, error) {
	page := referencePage{number: 1, size: 10}
	if raw := r.URL.Query().Get("page[number]"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			return referencePage{}, errReferenceInvalid
		}
		page.number = value
	}
	if raw := r.URL.Query().Get("page[size]"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 100 {
			return referencePage{}, errReferenceInvalid
		}
		page.size = value
	}
	page.offset = (page.number - 1) * page.size
	return page, nil
}

func writeReferenceCollection(w http.ResponseWriter, data any, page referencePage, total int, filters map[string]string) {
	pages := 0
	if total > 0 {
		pages = int(math.Ceil(float64(total) / float64(page.size)))
	}
	writeJSON(w, http.StatusOK, referenceResponse{
		Status: http.StatusOK, Message: "success", Data: data,
		Meta: &referencePageMeta{Page: referencePageInfo{Number: page.number, Size: page.size}, TotalPage: pages, Total: total, Filters: filters},
	})
}

func writeReferenceResult(w http.ResponseWriter, status int, data any) {
	message := "success"
	if status == http.StatusCreated {
		message = "created"
	}
	writeJSON(w, status, referenceResponse{Status: status, Message: message, Data: data})
}

func (h *Handlers) listWilayah(w http.ResponseWriter, r *http.Request) {
	page, err := parseReferencePage(r)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	level, parent := strings.TrimSpace(r.URL.Query().Get("filter[level]")), strings.TrimSpace(r.URL.Query().Get("filter[induk_kode]"))
	var levelCode any
	if level != "" {
		switch strings.ToLower(level) {
		case "provinsi":
			levelCode = "PROVINSI"
		case "kab_kota", "kabupaten_kota":
			levelCode = "KABUPATEN_KOTA"
		case "kecamatan":
			levelCode = "KECAMATAN"
		case "desa", "desa_kelurahan":
			levelCode = "DESA_KELURAHAN"
		default:
			writeReferenceError(w, errReferenceInvalid)
			return
		}
	}
	var total int
	if err := h.Pool.QueryRow(r.Context(), `SELECT count(*) FROM wilayah WHERE ($1::text IS NULL OR level = $1) AND ($2 = '' OR parent_kode = $2)`, levelCode, parent).Scan(&total); err != nil {
		writeReferenceError(w, err)
		return
	}
	rows, err := h.Pool.Query(r.Context(), `
		SELECT kode, nama,
			CASE level WHEN 'PROVINSI' THEN 'provinsi' WHEN 'KABUPATEN_KOTA' THEN 'kab_kota'
				WHEN 'KECAMATAN' THEN 'kecamatan' ELSE 'desa' END,
			parent_kode, kode_bps, synced_at, sync_source
		FROM wilayah WHERE ($1::text IS NULL OR level = $1) AND ($2 = '' OR parent_kode = $2)
		ORDER BY kode OFFSET $3 LIMIT $4`, levelCode, parent, page.offset, page.size)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer rows.Close()
	items := make([]wilayahItem, 0)
	for rows.Next() {
		var item wilayahItem
		if err := rows.Scan(&item.Kode, &item.Nama, &item.Level, &item.IndukKode, &item.KodeBPS, &item.SyncedAt, &item.SyncSource); err != nil {
			writeReferenceError(w, err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeReferenceError(w, err)
		return
	}
	writeReferenceCollection(w, items, page, total, map[string]string{"level": level, "induk_kode": parent})
}

func (h *Handlers) listFaskes(w http.ResponseWriter, r *http.Request) {
	page, err := parseReferencePage(r)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	kabKota := strings.TrimSpace(r.URL.Query().Get("filter[kab_kota_kode]"))
	var total int
	if err := h.Pool.QueryRow(r.Context(), `SELECT count(*) FROM facilities f JOIN regions r ON r.id = f.region_id WHERE ($1 = '' OR r.code = $1)`, kabKota).Scan(&total); err != nil {
		writeReferenceError(w, err)
		return
	}
	items, err := h.queryFaskes(r, `($1 = '' OR r.code = $1)`, []any{kabKota}, page)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	writeReferenceCollection(w, items, page, total, map[string]string{"kab_kota_kode": kabKota})
}

func (h *Handlers) getFaskes(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if !validUUID(id) {
		writeReferenceError(w, errReferenceInvalid)
		return
	}
	items, err := h.queryFaskes(r, "f.id = $1::uuid", []any{id}, referencePage{number: 1, size: 1})
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	if len(items) == 0 {
		writeReferenceErrorStatus(w, http.StatusNotFound, "faskes_not_found")
		return
	}
	writeReferenceResult(w, http.StatusOK, items[0])
}

func (h *Handlers) queryFaskes(r *http.Request, filter string, args []any, page referencePage) ([]faskesItem, error) {
	queryArgs := append(append([]any{}, args...), page.offset, page.size)
	rows, err := h.Pool.Query(r.Context(), fmt.Sprintf(`
		SELECT f.id::text, f.created_at, f.updated_at, f.satusehat_code, f.code, f.name,
			f.facility_type, f.jenis_nama, f.subjenis_kode, f.subjenis_nama, f.address,
			f.phone, f.email, f.village_code, f.district_code, r.code, f.latitude, f.longitude,
			f.is_active, f.source, f.synced_at, f.legacy_kode_sar
		FROM facilities f JOIN regions r ON r.id = f.region_id
		WHERE %s ORDER BY f.name, f.id OFFSET $%d LIMIT $%d`, filter, len(args)+1, len(args)+2), queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]faskesItem, 0)
	for rows.Next() {
		var item faskesItem
		if err := rows.Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt, &item.KodeSATUSEHAT, &item.KodeSarana, &item.Nama,
			&item.JenisKode, &item.JenisNama, &item.SubjenisKode, &item.SubjenisNama, &item.Alamat, &item.Telp,
			&item.Email, &item.DesaKode, &item.KecamatanKode, &item.KabKotaKode, &item.Latitude, &item.Longitude,
			&item.Aktif, &item.Source, &item.SyncedAt, &item.LegacyKodeSarana); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (h *Handlers) listDusun(w http.ResponseWriter, r *http.Request) {
	page, err := parseReferencePage(r)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	desa := strings.TrimSpace(r.URL.Query().Get("filter[desa_kode]"))
	var total int
	if err := h.Pool.QueryRow(r.Context(), `SELECT count(*) FROM dusun WHERE ($1 = '' OR village_code = $1)`, desa).Scan(&total); err != nil {
		writeReferenceError(w, err)
		return
	}
	rows, err := h.Pool.Query(r.Context(), `
		SELECT kode, village_code, nama, jenis, source, aktif, created_at, updated_at
		FROM dusun WHERE ($1 = '' OR village_code = $1) ORDER BY kode OFFSET $2 LIMIT $3`, desa, page.offset, page.size)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer rows.Close()
	items := make([]dusunItem, 0)
	for rows.Next() {
		var item dusunItem
		if err := rows.Scan(&item.Kode, &item.DesaKode, &item.Nama, &item.Jenis, &item.Source, &item.Aktif, &item.CreatedAt, &item.UpdatedAt); err != nil {
			writeReferenceError(w, err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeReferenceError(w, err)
		return
	}
	writeReferenceCollection(w, items, page, total, map[string]string{"desa_kode": desa})
}

func (h *Handlers) listPosyandu(w http.ResponseWriter, r *http.Request) {
	page, err := parseReferencePage(r)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	desa := strings.TrimSpace(r.URL.Query().Get("filter[desa_kode]"))
	var total int
	if err := h.Pool.QueryRow(r.Context(), `SELECT count(*) FROM posyandu WHERE deleted_at IS NULL AND ($1 = '' OR village_code = $1)`, desa).Scan(&total); err != nil {
		writeReferenceError(w, err)
		return
	}
	rows, err := h.Pool.Query(r.Context(), `
		SELECT id::text, created_at, updated_at, name, village_code, dusun_code, managing_facility_id::text,
			(status = 'active'), source, legacy_id, updated_by_user_id::text, updated_by_name
		FROM posyandu WHERE deleted_at IS NULL AND ($1 = '' OR village_code = $1)
		ORDER BY name, id OFFSET $2 LIMIT $3`, desa, page.offset, page.size)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer rows.Close()
	items := make([]posyanduItem, 0)
	for rows.Next() {
		var item posyanduItem
		if err := rows.Scan(&item.ID, &item.CreatedAt, &item.UpdatedAt, &item.Nama, &item.DesaKode, &item.DusunKode,
			&item.FaskesID, &item.Aktif, &item.Source, &item.LegacyID, &item.UpdatedByUserID, &item.UpdatedByName); err != nil {
			writeReferenceError(w, err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeReferenceError(w, err)
		return
	}
	writeReferenceCollection(w, items, page, total, map[string]string{"desa_kode": desa})
}

func (h *Handlers) listProfesi(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Pool.Query(r.Context(), `SELECT kode, nama, kelompok, urutan, aktif FROM ref_profesi ORDER BY urutan, kode`)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer rows.Close()
	items := make([]profesiItem, 0)
	for rows.Next() {
		var item profesiItem
		if err := rows.Scan(&item.Kode, &item.Nama, &item.Kelompok, &item.Urutan, &item.Aktif); err != nil {
			writeReferenceError(w, err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeReferenceError(w, err)
		return
	}
	writeReferenceResult(w, http.StatusOK, items)
}

func (h *Handlers) listVaksin(w http.ResponseWriter, r *http.Request) {
	page, err := parseReferencePage(r)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	var total int
	if err := h.Pool.QueryRow(r.Context(), `SELECT count(*) FROM ref_vaksin`).Scan(&total); err != nil {
		writeReferenceError(w, err)
		return
	}
	rows, err := h.Pool.Query(r.Context(), `SELECT kfa_code, display, COALESCE(vaccine_group, ''), active, dipakai FROM ref_vaksin ORDER BY display, kfa_code OFFSET $1 LIMIT $2`, page.offset, page.size)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer rows.Close()
	items := make([]vaksinItem, 0)
	for rows.Next() {
		var item vaksinItem
		if err := rows.Scan(&item.KFACode, &item.Nama, &item.VaccineGroup, &item.KFAActive, &item.Dipakai); err != nil {
			writeReferenceError(w, err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeReferenceError(w, err)
		return
	}
	writeReferenceCollection(w, items, page, total, nil)
}

func (h *Handlers) listWilayahKerja(w http.ResponseWriter, r *http.Request) {
	page, err := parseReferencePage(r)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	desa := strings.TrimSpace(r.URL.Query().Get("filter[desa_kode]"))
	var total int
	if err := h.Pool.QueryRow(r.Context(), `SELECT count(*) FROM wilayah_kerja WHERE ($1 = '' OR desa_kode = $1)`, desa).Scan(&total); err != nil {
		writeReferenceError(w, err)
		return
	}
	rows, err := h.Pool.Query(r.Context(), `
		SELECT desa_kode, faskes_id::text, source, created_at, updated_at, updated_by_user_id::text, updated_by_name
		FROM wilayah_kerja WHERE ($1 = '' OR desa_kode = $1) ORDER BY desa_kode OFFSET $2 LIMIT $3`, desa, page.offset, page.size)
	if err != nil {
		writeReferenceError(w, err)
		return
	}
	defer rows.Close()
	items := make([]wilayahKerjaItem, 0)
	for rows.Next() {
		var item wilayahKerjaItem
		if err := rows.Scan(&item.DesaKode, &item.FaskesID, &item.Source, &item.CreatedAt, &item.UpdatedAt, &item.UpdatedByUserID, &item.UpdatedByName); err != nil {
			writeReferenceError(w, err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeReferenceError(w, err)
		return
	}
	writeReferenceCollection(w, items, page, total, map[string]string{"desa_kode": desa})
}

func validUUID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	for i, r := range value {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			continue
		}
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
			return false
		}
	}
	return true
}
