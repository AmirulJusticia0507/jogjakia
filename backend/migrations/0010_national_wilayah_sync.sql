-- Metadata and indexes for repeatable nationwide wilayah imports.
ALTER TABLE wilayah
    ADD COLUMN sync_source text NOT NULL DEFAULT 'manual';

CREATE UNIQUE INDEX uq_wilayah_kode_bps
    ON wilayah (kode_bps) WHERE kode_bps IS NOT NULL;
CREATE INDEX idx_wilayah_level_parent_kode
    ON wilayah (level, parent_kode, kode);

CREATE TABLE wilayah_sync_runs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    source text NOT NULL,
    source_release text NOT NULL,
    file_sha256 text NOT NULL CHECK (file_sha256 ~ '^[0-9a-f]{64}$'),
    imported_count integer NOT NULL CHECK (imported_count > 0),
    imported_at timestamptz NOT NULL DEFAULT now()
);
