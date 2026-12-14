-- Minimal master data needed by the clinical resource schema.
-- Existing facilities and regions remain the system of record for facilities and DIY administration.
CREATE TABLE wilayah (
    kode TEXT PRIMARY KEY,
    nama TEXT NOT NULL,
    level TEXT NOT NULL CHECK (level IN ('PROVINSI', 'KABUPATEN_KOTA', 'KECAMATAN', 'DESA_KELURAHAN')),
    parent_kode TEXT REFERENCES wilayah(kode),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((level = 'PROVINSI' AND parent_kode IS NULL) OR (level <> 'PROVINSI' AND parent_kode IS NOT NULL)),
    UNIQUE (kode, level)
);

INSERT INTO wilayah (kode, nama, level)
SELECT code, name, 'PROVINSI' FROM regions WHERE code = '34';
INSERT INTO wilayah (kode, nama, level, parent_kode)
SELECT child.code, child.name, 'KABUPATEN_KOTA', parent.code
FROM regions child JOIN regions parent ON parent.id = child.parent_id
WHERE child.level = 'KABKOTA' AND parent.code = '34';

CREATE TABLE dusun (
    kode TEXT PRIMARY KEY,
    nama TEXT NOT NULL,
    village_code TEXT NOT NULL,
    village_level TEXT NOT NULL DEFAULT 'DESA_KELURAHAN' CHECK (village_level = 'DESA_KELURAHAN'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (village_code, village_level) REFERENCES wilayah(kode, level)
);

CREATE TABLE posyandu (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code TEXT UNIQUE,
    name TEXT NOT NULL,
    managing_facility_id UUID NOT NULL REFERENCES facilities(id),
    village_code TEXT REFERENCES wilayah(kode),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Seed this table only from an authoritative KFA reference release.
CREATE TABLE ref_vaksin (
    kfa_code TEXT PRIMARY KEY,
    display TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
