-- Data klinis KIA; nama tabel dan kolom mengikuti resource FHIR R4 profil SATUSEHAT dalam snake_case.
-- Identitas orang yang ada di DTSEN tetap di people-service; di sini hanya tautan dan data klinis.
-- Kolom created_by_* dan updated_by_* menyalin siapa yang menulis, seperti tabel lain.

-- ── Pasien ──────────────────────────────────────────────────────────────

-- Patient; id = uuid DTSEN bila dikenal saat dibuat, selain itu uuid baru, dan tidak pernah diganti.
CREATE TABLE patient (
    id                     uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at             timestamptz NOT NULL DEFAULT now(),
    updated_at             timestamptz NOT NULL DEFAULT now(),
    deleted_at             timestamptz,
    created_by_user_id     uuid,
    created_by_name        text,
    updated_by_user_id     uuid,
    updated_by_name        text,
    source                 text        NOT NULL CHECK (source IN ('dtsen', 'lokal')),
    people_service_ref_id  text,
    is_temporary_infant    boolean     NOT NULL DEFAULT false,
    mother_patient_id      uuid        REFERENCES patient (id),
    birth_order            smallint    CHECK (birth_order >= 1),
    -- Identitas lokal hanya untuk orang yang belum ada di DTSEN, misalnya bayi tanpa NIK.
    name_text              text,
    birth_date             date,
    -- Jam lahir bayi (KMK 1423); dikirim sebagai ekstensi FHIR patient-birthTime.
    birth_time             time,
    gender                text        CHECK (gender IN ('male', 'female', 'other', 'unknown')),
    birth_place            text,
    multiple_birth_integer smallint    CHECK (multiple_birth_integer >= 0),
    citizenship_status     text        CHECK (citizenship_status IN ('WNI', 'WNA')),
    deceased_date_time     timestamptz,
    CHECK (source <> 'lokal' OR (name_text IS NOT NULL AND birth_date IS NOT NULL AND gender IS NOT NULL)),
    CHECK ((mother_patient_id IS NULL) = (birth_order IS NULL)),
    CHECK (NOT is_temporary_infant OR (source = 'lokal' AND mother_patient_id IS NOT NULL AND birth_date IS NOT NULL))
);
CREATE INDEX idx_patient_deleted_at ON patient (deleted_at);
CREATE UNIQUE INDEX uq_patient_people_service_ref ON patient (people_service_ref_id)
    WHERE deleted_at IS NULL AND people_service_ref_id IS NOT NULL;
CREATE UNIQUE INDEX uq_patient_infant_birth_order ON patient (mother_patient_id, birth_date, birth_order)
    WHERE deleted_at IS NULL AND is_temporary_infant;

-- Patient.identifier; system dipetakan ke https://fhir.kemkes.go.id/id/<system> kecuali rekam-medis, people-id, dan legacy.
CREATE TABLE patient_identifier (
    id                 uuid        PRIMARY KEY,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    deleted_at         timestamptz,
    created_by_user_id uuid,
    created_by_name    text,
    patient_id         uuid        NOT NULL REFERENCES patient (id),
    system             text        NOT NULL CHECK (system IN ('nik', 'nik-ibu', 'ihs-number', 'kk', 'paspor', 'rekam-medis', 'people-id', 'legacy')),
    value              text        NOT NULL,
    -- Faskes penerbit; wajib untuk nomor rekam medis karena penomorannya per faskes.
    assigner_id        uuid        REFERENCES facilities (id),
    CHECK (system NOT IN ('nik', 'nik-ibu', 'kk') OR value ~ '^[0-9]{16}$'),
    CHECK ((system = 'rekam-medis') = (assigner_id IS NOT NULL)),
    -- NIK dummy KMK 1423 hanya untuk ekspor, tidak disimpan.
    CHECK (value <> '9999999999999999')
);
-- NIK ibu dan KK boleh dipakai beberapa orang; identifier lain unik.
CREATE UNIQUE INDEX uq_patient_identifier ON patient_identifier (system, value)
    WHERE deleted_at IS NULL AND system NOT IN ('nik-ibu', 'kk', 'rekam-medis');
CREATE UNIQUE INDEX uq_patient_identifier_rekam_medis ON patient_identifier (assigner_id, value)
    WHERE deleted_at IS NULL AND system = 'rekam-medis';
CREATE UNIQUE INDEX uq_patient_identifier_satu ON patient_identifier (patient_id, system)
    WHERE deleted_at IS NULL AND system IN ('nik', 'nik-ibu', 'ihs-number', 'people-id');
CREATE INDEX idx_patient_identifier_value ON patient_identifier (system, value) WHERE deleted_at IS NULL;
CREATE INDEX idx_patient_identifier_patient ON patient_identifier (patient_id) WHERE deleted_at IS NULL;

-- RelatedPerson; kode HL7 v3 RoleCode seperti SATUSEHAT (MTH ibu, FTH ayah, SPS pasangan).
CREATE TABLE related_person (
    id                 uuid        PRIMARY KEY,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    deleted_at         timestamptz,
    created_by_user_id uuid,
    created_by_name    text,
    patient_id         uuid        NOT NULL REFERENCES patient (id),
    related_patient_id uuid        NOT NULL REFERENCES patient (id),
    relationship_code  text        NOT NULL CHECK (relationship_code IN ('MTH', 'FTH', 'SPS')),
    period_start       date,
    period_end         date,
    satusehat_id       text,
    CHECK (patient_id <> related_patient_id),
    CHECK (period_end IS NULL OR period_start IS NULL OR period_end >= period_start)
);
CREATE UNIQUE INDEX uq_related_person ON related_person (patient_id, related_patient_id, relationship_code)
    WHERE deleted_at IS NULL;
CREATE INDEX idx_related_person_related ON related_person (related_patient_id) WHERE deleted_at IS NULL;

-- ── Lokasi pelayanan ────────────────────────────────────────────────────

-- Location milik faskes; posyandu dicatat sebagai lokasi puskesmas pembinanya.
CREATE TABLE location (
    id                       uuid        PRIMARY KEY,
    created_at               timestamptz NOT NULL DEFAULT now(),
    updated_at               timestamptz NOT NULL DEFAULT now(),
    deleted_at               timestamptz,
    created_by_user_id       uuid,
    created_by_name          text,
    managing_organization_id uuid        NOT NULL REFERENCES facilities (id),
    -- Kode HL7 location-physical-type: ro ruang, bu gedung, si tempat di luar gedung.
    physical_type            text        NOT NULL CHECK (physical_type IN ('ro', 'bu', 'si')),
    name                     text        NOT NULL,
    posyandu_id              uuid        REFERENCES posyandu (id),
    village_code             text        REFERENCES wilayah (kode),
    status                   text        NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'inactive')),
    satusehat_id             text
);
CREATE UNIQUE INDEX uq_location_posyandu ON location (posyandu_id) WHERE deleted_at IS NULL AND posyandu_id IS NOT NULL;
CREATE INDEX idx_location_faskes ON location (managing_organization_id) WHERE deleted_at IS NULL;

-- ── Episode dan kunjungan ───────────────────────────────────────────────

-- EpisodeOfCare; type_code dari CodeSystem episodeofcare-type Kemenkes (ANC, PNC, TB-SO, ...).
CREATE TABLE episode_of_care (
    id                       uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at               timestamptz NOT NULL DEFAULT now(),
    updated_at               timestamptz NOT NULL DEFAULT now(),
    deleted_at               timestamptz,
    created_by_user_id       uuid,
    created_by_name          text,
    updated_by_user_id       uuid,
    updated_by_name          text,
    patient_id               uuid        NOT NULL REFERENCES patient (id),
    type_code                text        NOT NULL,
    status                   text        NOT NULL CHECK (status IN ('planned', 'waitlist', 'active', 'onhold', 'finished', 'cancelled', 'entered-in-error')),
    managing_organization_id uuid        NOT NULL REFERENCES facilities (id),
    -- ANC mulai dari HPHT.
    period_start             date        NOT NULL,
    -- HPL estimasi HPHT + 280 hari; tidak menggantikan koreksi klinis.
    estimated_due_date        date GENERATED ALWAYS AS (
        CASE WHEN type_code = 'ANC' THEN period_start + 280 ELSE NULL END
    ) STORED,
    period_end               date,
    -- Episode asal, misalnya PNC menunjuk ANC kehamilannya.
    part_of_id               uuid        REFERENCES episode_of_care (id),
    satusehat_id             text,
    legacy_id                text,
    CHECK (period_end IS NULL OR period_end >= period_start)
);
-- Satu orang tidak punya dua episode sejenis yang masih berjalan; jenis berbeda boleh bersamaan.
CREATE UNIQUE INDEX uq_episode_of_care_berjalan ON episode_of_care (patient_id, type_code)
    WHERE deleted_at IS NULL AND status IN ('waitlist', 'active');
CREATE INDEX idx_episode_of_care_patient ON episode_of_care (patient_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_episode_of_care_faskes ON episode_of_care (managing_organization_id, type_code, status) WHERE deleted_at IS NULL;

-- Alamat tinggal, dicatat per episode supaya riwayat pindah tetap ada.
CREATE TABLE alamat_tinggal (
    id                 uuid        PRIMARY KEY,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    deleted_at         timestamptz,
    created_by_user_id uuid,
    created_by_name    text,
    patient_id         uuid        NOT NULL REFERENCES patient (id),
    episode_of_care_id uuid        REFERENCES episode_of_care (id),
    line               text,
    rt                 text        CHECK (rt ~ '^[0-9]{3}$'),
    rw                 text        CHECK (rw ~ '^[0-9]{3}$'),
    village_code       text        NOT NULL REFERENCES wilayah (kode),
    dusun_code         text        REFERENCES dusun (kode),
    period_start       date,
    period_end         date,
    CHECK (period_end IS NULL OR period_start IS NULL OR period_end >= period_start)
);
CREATE INDEX idx_alamat_tinggal_patient ON alamat_tinggal (patient_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_alamat_tinggal_desa ON alamat_tinggal (village_code) WHERE deleted_at IS NULL;

-- Encounter; payment_type mengikuti KMK 1423: 1 JKN, 2 Mandiri, 3 Asuransi lain.
CREATE TABLE encounter (
    id                  uuid        PRIMARY KEY,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    deleted_at          timestamptz,
    created_by_user_id  uuid,
    created_by_name     text,
    updated_by_user_id  uuid,
    updated_by_name     text,
    subject_id          uuid        NOT NULL REFERENCES patient (id),
    -- Nomor kunjungan program, misalnya system episodeofcare/ANC dengan value K1.
    identifier_system   text,
    identifier_value    text,
    status              text        NOT NULL CHECK (status IN ('planned', 'arrived', 'triaged', 'in-progress', 'onleave', 'finished', 'cancelled', 'entered-in-error', 'unknown')),
    -- Kode HL7 v3-ActCode: AMB rawat jalan, FLD luar gedung/posyandu, HH kunjungan rumah.
    class_code          text        NOT NULL CHECK (class_code IN ('AMB', 'FLD', 'HH', 'IMP', 'EMER', 'VR')),
    service_provider_id uuid        NOT NULL REFERENCES facilities (id),
    location_id         uuid        REFERENCES location (id),
    participant_user_id uuid,
    participant_name    text,
    period_start        timestamptz NOT NULL,
    period_end          timestamptz,
    reason_code         text,
    reason_text         text,
    payment_type        smallint    CHECK (payment_type IN (1, 2, 3)),
    payment_note        text,
    note                text,
    satusehat_id        text,
    legacy_id           text,
    CHECK ((identifier_system IS NULL) = (identifier_value IS NULL)),
    CHECK (period_end IS NULL OR period_end >= period_start)
);
CREATE INDEX idx_encounter_subject ON encounter (subject_id, period_start) WHERE deleted_at IS NULL;
CREATE INDEX idx_encounter_faskes ON encounter (service_provider_id, period_start) WHERE deleted_at IS NULL;
CREATE INDEX idx_encounter_legacy ON encounter (legacy_id) WHERE legacy_id IS NOT NULL;

-- Encounter.episodeOfCare; satu kunjungan bisa masuk beberapa episode, misalnya ANC dan TB.
CREATE TABLE encounter_episode (
    encounter_id       uuid        NOT NULL REFERENCES encounter (id),
    episode_of_care_id uuid        NOT NULL REFERENCES episode_of_care (id),
    created_at         timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (encounter_id, episode_of_care_id)
);
CREATE INDEX idx_encounter_episode_episode ON encounter_episode (episode_of_care_id);

-- Encounter.statusHistory; SATUSEHAT meminta waktu arrived, in-progress, dan finished.
CREATE TABLE encounter_status_history (
    id           uuid        PRIMARY KEY,
    encounter_id uuid        NOT NULL REFERENCES encounter (id),
    status       text        NOT NULL CHECK (status IN ('planned', 'arrived', 'triaged', 'in-progress', 'onleave', 'finished', 'cancelled', 'entered-in-error', 'unknown')),
    period_start timestamptz NOT NULL,
    period_end   timestamptz,
    CHECK (period_end IS NULL OR period_end >= period_start)
);
CREATE INDEX idx_encounter_status_history ON encounter_status_history (encounter_id, period_start);

-- ── Isi kunjungan ───────────────────────────────────────────────────────

-- Observation; jenis pemeriksaan per episode diatur di ref_observasi, bukan kolom tetap.
CREATE TABLE observation (
    id                  uuid        PRIMARY KEY,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    deleted_at          timestamptz,
    created_by_user_id  uuid,
    created_by_name     text,
    subject_id          uuid        NOT NULL REFERENCES patient (id),
    encounter_id        uuid        REFERENCES encounter (id),
    status              text        NOT NULL DEFAULT 'final' CHECK (status IN ('preliminary', 'final', 'amended', 'cancelled', 'entered-in-error')),
    category            text        NOT NULL CHECK (category IN ('vital-signs', 'exam', 'laboratory', 'survey', 'social-history', 'imaging', 'procedure', 'therapy', 'activity')),
    -- loinc, snomed, atau kemkes; dipetakan ke URI saat dikirim.
    code_system         text        NOT NULL,
    code                text        NOT NULL,
    code_display        text,
    value_quantity      numeric,
    -- Satuan UCUM, misalnya kg, cm, mm[Hg], Cel, /min.
    value_unit          text,
    value_code_system   text,
    value_code          text,
    value_string        text,
    value_boolean       boolean,
    value_date_time     timestamptz,
    body_site_code      text,
    interpretation_code text,
    effective_date_time timestamptz NOT NULL,
    performer_user_id   uuid,
    performer_name      text,
    satusehat_id        text,
    legacy_id           text,
    CHECK (value_quantity IS NULL OR value_unit IS NOT NULL),
    CHECK ((value_code_system IS NULL) = (value_code IS NULL))
);
CREATE INDEX idx_observation_encounter ON observation (encounter_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_observation_subject_code ON observation (subject_id, code_system, code, effective_date_time) WHERE deleted_at IS NULL;

-- Condition; diagnosis ICD-10, diagnosis_rank 1 = utama.
CREATE TABLE condition (
    id                 uuid        PRIMARY KEY,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    deleted_at         timestamptz,
    created_by_user_id uuid,
    created_by_name    text,
    subject_id         uuid        NOT NULL REFERENCES patient (id),
    encounter_id       uuid        REFERENCES encounter (id),
    category           text        NOT NULL DEFAULT 'encounter-diagnosis' CHECK (category IN ('encounter-diagnosis', 'problem-list-item')),
    clinical_status    text        NOT NULL DEFAULT 'active' CHECK (clinical_status IN ('active', 'recurrence', 'relapse', 'inactive', 'remission', 'resolved')),
    code_system        text        NOT NULL DEFAULT 'icd-10',
    code               text        NOT NULL,
    code_display       text,
    diagnosis_rank     smallint    CHECK (diagnosis_rank >= 1),
    onset_date_time    timestamptz,
    recorded_date      timestamptz NOT NULL DEFAULT now(),
    recorder_user_id   uuid,
    recorder_name      text,
    note               text,
    satusehat_id       text,
    legacy_id          text
);
CREATE INDEX idx_condition_encounter ON condition (encounter_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_condition_subject ON condition (subject_id, code) WHERE deleted_at IS NULL;

-- Procedure; tindakan dan konseling, kode ICD-9-CM atau SNOMED.
CREATE TABLE procedure (
    id                  uuid        PRIMARY KEY,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    deleted_at          timestamptz,
    created_by_user_id  uuid,
    created_by_name     text,
    subject_id          uuid        NOT NULL REFERENCES patient (id),
    encounter_id        uuid        REFERENCES encounter (id),
    status              text        NOT NULL DEFAULT 'completed' CHECK (status IN ('preparation', 'in-progress', 'not-done', 'on-hold', 'stopped', 'completed', 'entered-in-error', 'unknown')),
    code_system         text        NOT NULL,
    code                text        NOT NULL,
    code_display        text,
    performed_date_time timestamptz NOT NULL,
    performer_user_id   uuid,
    performer_name      text,
    note                text,
    satusehat_id        text,
    legacy_id           text
);
CREATE INDEX idx_procedure_encounter ON procedure (encounter_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_procedure_subject ON procedure (subject_id) WHERE deleted_at IS NULL;

-- Immunization; vaksin dari ref_vaksin (KFA).
CREATE TABLE immunization (
    id                   uuid        PRIMARY KEY,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now(),
    deleted_at           timestamptz,
    created_by_user_id   uuid,
    created_by_name      text,
    subject_id           uuid        NOT NULL REFERENCES patient (id),
    encounter_id         uuid        REFERENCES encounter (id),
    status               text        NOT NULL DEFAULT 'completed' CHECK (status IN ('completed', 'entered-in-error', 'not-done')),
    vaccine_code         text        NOT NULL REFERENCES ref_vaksin (kfa_code),
    vaccine_display      text,
    dose_number          smallint    CHECK (dose_number >= 1),
    -- Alasan program, misalnya IM-WUS.
    reason_code          text,
    lot_number           text,
    expiration_date      date,
    occurrence_date_time timestamptz NOT NULL,
    performer_user_id    uuid,
    performer_name       text,
    satusehat_id         text,
    legacy_id            text
);
CREATE INDEX idx_immunization_subject ON immunization (subject_id, occurrence_date_time) WHERE deleted_at IS NULL;
CREATE INDEX idx_immunization_encounter ON immunization (encounter_id) WHERE deleted_at IS NULL;

-- MedicationDispense; obat yang diberikan, misalnya TTD dan MMS, kode KFA.
CREATE TABLE medication_dispense (
    id                 uuid        PRIMARY KEY,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    deleted_at         timestamptz,
    created_by_user_id uuid,
    created_by_name    text,
    subject_id         uuid        NOT NULL REFERENCES patient (id),
    encounter_id       uuid        REFERENCES encounter (id),
    status             text        NOT NULL DEFAULT 'completed' CHECK (status IN ('preparation', 'in-progress', 'cancelled', 'on-hold', 'completed', 'entered-in-error', 'stopped', 'declined', 'unknown')),
    medication_code    text        NOT NULL,
    medication_display text,
    quantity_value     numeric     CHECK (quantity_value > 0),
    quantity_unit      text,
    dosage_text        text,
    when_handed_over   timestamptz NOT NULL,
    performer_user_id  uuid,
    performer_name     text,
    satusehat_id       text,
    legacy_id          text,
    CHECK (quantity_value IS NULL OR quantity_unit IS NOT NULL)
);
CREATE INDEX idx_medication_dispense_subject ON medication_dispense (subject_id, when_handed_over) WHERE deleted_at IS NULL;
CREATE INDEX idx_medication_dispense_encounter ON medication_dispense (encounter_id) WHERE deleted_at IS NULL;

-- ServiceRequest; rujukan ke faskes lain.
CREATE TABLE service_request (
    id                        uuid        PRIMARY KEY,
    created_at                timestamptz NOT NULL DEFAULT now(),
    updated_at                timestamptz NOT NULL DEFAULT now(),
    deleted_at                timestamptz,
    created_by_user_id        uuid,
    created_by_name           text,
    subject_id                uuid        NOT NULL REFERENCES patient (id),
    encounter_id              uuid        REFERENCES encounter (id),
    status                    text        NOT NULL DEFAULT 'active' CHECK (status IN ('draft', 'active', 'on-hold', 'revoked', 'completed', 'entered-in-error', 'unknown')),
    intent                    text        NOT NULL DEFAULT 'order' CHECK (intent IN ('proposal', 'plan', 'order')),
    code_system               text,
    code                      text,
    code_display              text,
    reason_code               text,
    reason_text               text,
    performer_organization_id uuid        REFERENCES facilities (id),
    authored_on               timestamptz NOT NULL,
    requester_user_id         uuid,
    requester_name            text,
    note                      text,
    satusehat_id              text,
    legacy_id                 text
);
CREATE INDEX idx_service_request_subject ON service_request (subject_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_service_request_tujuan ON service_request (performer_organization_id, status) WHERE deleted_at IS NULL;

-- Kejadian penting yang bukan resource FHIR tersendiri; persalinan, abortus, dan kematian menutup episode ANC.
CREATE TABLE kejadian (
    id                 uuid        PRIMARY KEY,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    deleted_at         timestamptz,
    created_by_user_id uuid,
    created_by_name    text,
    subject_id         uuid        NOT NULL REFERENCES patient (id),
    encounter_id       uuid        REFERENCES encounter (id),
    episode_of_care_id uuid        REFERENCES episode_of_care (id),
    jenis              text        NOT NULL CHECK (jenis IN ('persalinan', 'abortus', 'kematian')),
    occurred_at        timestamptz NOT NULL,
    detail             jsonb       NOT NULL DEFAULT '{}'::jsonb,
    legacy_id          text
);
CREATE INDEX idx_kejadian_subject ON kejadian (subject_id, occurred_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_kejadian_episode ON kejadian (episode_of_care_id) WHERE deleted_at IS NULL;
-- Adverse events are separate from labor/death events and always reference a recorded immunization.
CREATE TABLE kipi_event (
    id                 uuid        PRIMARY KEY,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    deleted_at         timestamptz,
    created_by_user_id uuid,
    created_by_name    text,
    subject_id         uuid        NOT NULL REFERENCES patient (id),
    immunization_id    uuid        NOT NULL REFERENCES immunization (id),
    encounter_id       uuid        REFERENCES encounter (id),
    occurred_at        timestamptz NOT NULL,
    detail             jsonb       NOT NULL DEFAULT '{}'::jsonb,
    legacy_id          text
);
CREATE INDEX idx_kipi_event_subject ON kipi_event (subject_id, occurred_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_kipi_event_immunization ON kipi_event (immunization_id) WHERE deleted_at IS NULL;

-- ── Referensi ───────────────────────────────────────────────────────────

-- Kode terminologi yang dipakai (SATUSEHAT, LOINC, SNOMED, KMK 1423); hanya yang dipakai, bukan seluruh kamus.
CREATE TABLE ref_kode (
    system  text    NOT NULL,
    code    text    NOT NULL,
    display text    NOT NULL,
    aktif   boolean NOT NULL DEFAULT true,
    PRIMARY KEY (system, code)
);

-- Pemeriksaan yang ditampilkan per jenis episode, beserta tipe nilai dan satuannya.
CREATE TABLE ref_observasi (
    episode_type text     NOT NULL,
    code_system  text     NOT NULL,
    code         text     NOT NULL,
    code_display text     NOT NULL,
    category     text     NOT NULL CHECK (category IN ('vital-signs', 'exam', 'laboratory', 'survey', 'social-history', 'imaging', 'procedure', 'therapy', 'activity')),
    value_type   text     NOT NULL CHECK (value_type IN ('quantity', 'code', 'string', 'boolean', 'date_time')),
    unit         text,
    -- Sistem kode untuk nilai bertipe code, misalnya pilihan presentasi janin di ref_kode.
    value_system text,
    required     boolean  NOT NULL DEFAULT false,
    -- Cukup sekali per episode, misalnya LILA dan tinggi badan.
    once_only    boolean  NOT NULL DEFAULT false,
    sort_order   integer  NOT NULL,
    aktif        boolean  NOT NULL DEFAULT true,
    PRIMARY KEY (episode_type, code_system, code),
    CHECK (value_type <> 'quantity' OR unit IS NOT NULL),
    CHECK (value_type <> 'code' OR value_system IS NOT NULL)
);

