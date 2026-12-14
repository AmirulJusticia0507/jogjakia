-- Extend the JogjaKIA reference schema to support the healthcare-referensi API.
ALTER TABLE facilities
    ADD COLUMN satusehat_code text,
    ADD COLUMN jenis_nama text NOT NULL DEFAULT '',
    ADD COLUMN subjenis_kode text,
    ADD COLUMN subjenis_nama text,
    ADD COLUMN phone text,
    ADD COLUMN email text,
    ADD COLUMN village_code text REFERENCES wilayah (kode),
    ADD COLUMN district_code text REFERENCES wilayah (kode),
    ADD COLUMN latitude double precision,
    ADD COLUMN longitude double precision,
    ADD COLUMN source text NOT NULL DEFAULT 'local' CHECK (source IN ('satusehat', 'local')),
    ADD COLUMN synced_at timestamptz,
    ADD COLUMN legacy_kode_sar text,
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX uq_facilities_satusehat_code ON facilities (satusehat_code)
    WHERE satusehat_code IS NOT NULL;

ALTER TABLE dusun
    ADD COLUMN jenis text NOT NULL DEFAULT 'padukuhan' CHECK (jenis IN ('padukuhan', 'kampung')),
    ADD COLUMN source text NOT NULL DEFAULT 'local',
    ADD COLUMN aktif boolean NOT NULL DEFAULT true,
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE dusun ADD CONSTRAINT uq_dusun_code_village UNIQUE (kode, village_code);
ALTER TABLE dusun ADD CONSTRAINT ck_dusun_reference_code CHECK (kode ~ '^[0-9]{13}$');

ALTER TABLE posyandu
    ADD COLUMN dusun_code text,
    ADD COLUMN source text NOT NULL DEFAULT 'local',
    ADD COLUMN deleted_at timestamptz,
    ADD COLUMN updated_by_user_id uuid REFERENCES users (id),
    ADD COLUMN updated_by_name text;
ALTER TABLE posyandu ADD CONSTRAINT posyandu_dusun_village_fk
    FOREIGN KEY (dusun_code, village_code) REFERENCES dusun (kode, village_code);
CREATE INDEX idx_posyandu_active_village ON posyandu (village_code) WHERE deleted_at IS NULL;

ALTER TABLE ref_vaksin ADD COLUMN dipakai boolean NOT NULL DEFAULT false;

CREATE TABLE wilayah_kerja (
    desa_kode text PRIMARY KEY REFERENCES wilayah (kode),
    faskes_id uuid NOT NULL REFERENCES facilities (id),
    source text NOT NULL DEFAULT 'local',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by_user_id uuid REFERENCES users (id),
    updated_by_name text
);
CREATE INDEX idx_wilayah_kerja_faskes ON wilayah_kerja (faskes_id);
