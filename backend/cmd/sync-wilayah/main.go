package main

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type wilayah struct {
	kode, nama, level, parent, kodeBPS string
}

var levelRank = map[string]int{
	"PROVINSI":       1,
	"KABUPATEN_KOTA": 2,
	"KECAMATAN":      3,
	"DESA_KELURAHAN": 4,
}

func main() {
	file := flag.String("file", "", "path to canonical wilayah CSV")
	source := flag.String("source", "", "source organization or system")
	release := flag.String("release", "", "source dataset release or publication date")
	apply := flag.Bool("apply", false, "apply the validated snapshot (default is dry-run)")
	flag.Parse()
	if *file == "" || strings.TrimSpace(*source) == "" || strings.TrimSpace(*release) == "" {
		log.Fatal("-file, -source, and -release are required")
	}

	rows, checksum, err := readSnapshot(*file)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("validated %d wilayah rows; sha256=%s; source=%q release=%q\n", len(rows), checksum, *source, *release)
	if !*apply {
		fmt.Println("dry-run only; rerun with -apply to write this snapshot")
		return
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required when -apply is set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()
	if err := applySnapshot(ctx, pool, rows, *source, *release, checksum); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("applied %d wilayah rows atomically\n", len(rows))
}

func readSnapshot(path string) ([]wilayah, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("read snapshot: %w", err)
	}
	checksumBytes := sha256.Sum256(data)
	checksum := hex.EncodeToString(checksumBytes[:])
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(data), "\ufeff")))
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return nil, "", fmt.Errorf("read CSV header: %w", err)
	}
	for i := range header {
		header[i] = strings.ToLower(strings.TrimSpace(header[i]))
	}
	want := []string{"kode", "nama", "level", "parent_kode", "kode_bps"}
	if len(header) != len(want) {
		return nil, "", fmt.Errorf("CSV header must be: %s", strings.Join(want, ","))
	}
	for i := range want {
		if header[i] != want[i] {
			return nil, "", fmt.Errorf("CSV header must be: %s", strings.Join(want, ","))
		}
	}

	rows := make([]wilayah, 0, 100000)
	byCode := make(map[string]wilayah)
	byBPS := make(map[string]string)
	for line := 2; ; line++ {
		fields, readErr := reader.Read()
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return nil, "", fmt.Errorf("CSV line %d: %w", line, readErr)
		}
		if len(fields) != len(want) {
			return nil, "", fmt.Errorf("CSV line %d: expected %d columns", line, len(want))
		}
		row := wilayah{
			kode: strings.TrimSpace(fields[0]), nama: strings.TrimSpace(fields[1]),
			level: normalizeLevel(fields[2]), parent: strings.TrimSpace(fields[3]), kodeBPS: strings.TrimSpace(fields[4]),
		}
		if row.kode == "" || row.nama == "" || row.level == "" || !digits(row.kode) {
			return nil, "", fmt.Errorf("CSV line %d: kode and nama are required, and kode must contain digits only", line)
		}
		if row.kodeBPS == "" {
			row.kodeBPS = ""
		} else if !digits(row.kodeBPS) {
			return nil, "", fmt.Errorf("CSV line %d: kode_bps must contain digits only", line)
		}
		if _, exists := byCode[row.kode]; exists {
			return nil, "", fmt.Errorf("CSV line %d: duplicate kode %q", line, row.kode)
		}
		if row.kodeBPS != "" {
			if previous, exists := byBPS[row.kodeBPS]; exists {
				return nil, "", fmt.Errorf("CSV line %d: kode_bps %q is already assigned to %q", line, row.kodeBPS, previous)
			}
			byBPS[row.kodeBPS] = row.kode
		}
		byCode[row.kode] = row
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, "", errors.New("snapshot has no data rows")
	}
	for _, row := range rows {
		if row.level == "PROVINSI" {
			if row.parent != "" {
				return nil, "", fmt.Errorf("province %q must not have parent_kode", row.kode)
			}
			continue
		}
		parent, exists := byCode[row.parent]
		if !exists {
			return nil, "", fmt.Errorf("wilayah %q references missing parent_kode %q", row.kode, row.parent)
		}
		if levelRank[parent.level] != levelRank[row.level]-1 {
			return nil, "", fmt.Errorf("wilayah %q (%s) has invalid parent %q (%s)", row.kode, row.level, parent.kode, parent.level)
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if levelRank[rows[i].level] == levelRank[rows[j].level] {
			return rows[i].kode < rows[j].kode
		}
		return levelRank[rows[i].level] < levelRank[rows[j].level]
	})
	return rows, checksum, nil
}

func normalizeLevel(value string) string {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "PROVINSI", "PROVINCE":
		return "PROVINSI"
	case "KAB_KOTA", "KABUPATEN_KOTA", "KABUPATEN/KOTA", "KABUPATEN", "KOTA":
		return "KABUPATEN_KOTA"
	case "KECAMATAN", "DISTRICT":
		return "KECAMATAN"
	case "DESA", "KELURAHAN", "DESA_KELURAHAN", "VILLAGE":
		return "DESA_KELURAHAN"
	default:
		return ""
	}
}

func digits(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func applySnapshot(ctx context.Context, pool *pgxpool.Pool, rows []wilayah, source, release, checksum string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin import transaction: %w", err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('jogjakia:wilayah-sync'))`); err != nil {
		return fmt.Errorf("lock wilayah sync: %w", err)
	}
	if _, err := tx.Exec(ctx, `CREATE TEMP TABLE wilayah_sync_stage (
		kode text PRIMARY KEY, nama text NOT NULL, level text NOT NULL,
		parent_kode text, kode_bps text
	) ON COMMIT DROP`); err != nil {
		return fmt.Errorf("create import staging table: %w", err)
	}
	copyRows := make([][]any, 0, len(rows))
	for _, row := range rows {
		var parent any
		if row.parent != "" {
			parent = row.parent
		}
		var kodeBPS any
		if row.kodeBPS != "" {
			kodeBPS = row.kodeBPS
		}
		copyRows = append(copyRows, []any{row.kode, row.nama, row.level, parent, kodeBPS})
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"wilayah_sync_stage"},
		[]string{"kode", "nama", "level", "parent_kode", "kode_bps"}, pgx.CopyFromRows(copyRows)); err != nil {
		return fmt.Errorf("copy snapshot to staging table: %w", err)
	}
	for _, level := range []string{"PROVINSI", "KABUPATEN_KOTA", "KECAMATAN", "DESA_KELURAHAN"} {
		if _, err := tx.Exec(ctx, `
			INSERT INTO wilayah (kode, nama, level, parent_kode, kode_bps, synced_at, sync_source)
			SELECT kode, nama, level, parent_kode, kode_bps, now(), $1
			FROM wilayah_sync_stage WHERE level = $2 ORDER BY kode
			ON CONFLICT (kode) DO UPDATE SET nama = EXCLUDED.nama, level = EXCLUDED.level,
				parent_kode = EXCLUDED.parent_kode, kode_bps = EXCLUDED.kode_bps,
				synced_at = EXCLUDED.synced_at, sync_source = EXCLUDED.sync_source`, source, level); err != nil {
			return fmt.Errorf("upsert wilayah level %s: %w", level, err)
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO wilayah_sync_runs (source, source_release, file_sha256, imported_count) VALUES ($1, $2, $3, $4)`, source, release, checksum, len(rows)); err != nil {
		return fmt.Errorf("record sync run: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit import: %w", err)
	}
	return nil
}
