-- Catin tetanus-status history and Td administration metadata.
ALTER TABLE ref_vaksin
    ADD COLUMN vaccine_group text CHECK (vaccine_group IS NULL OR vaccine_group IN ('TD'));

INSERT INTO ref_vaksin (kfa_code, display, vaccine_group) VALUES
    ('93006988', 'Vaksin Diphteri Toxoid 2 Lf / Tetanus toxoid 7,5 Lf/0,5 mL Injeksi (BIO FARMA, 10)', 'TD'),
    ('93006989', 'Vaksin Diphteri Toxoid 2 Lf / Tetanus toxoid 7,5 Lf/0,5 mL Injeksi (BIO FARMA)', 'TD'),
    ('93014731', 'Vaksin Diphteri Toxoid 2 Lf / Tetanus toxoid 7,5 Lf/0,5 mL Injeksi (Bio Td, 1)', 'TD');

CREATE TABLE catin_screening (
    id                 uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    episode_of_care_id uuid        NOT NULL REFERENCES episode_of_care (id),
    screened_at        timestamptz NOT NULL,
    tetanus_status     text        NOT NULL CHECK (tetanus_status IN ('T0', 'T1', 'T2', 'T3', 'T4', 'T5')),
    created_by_user_id uuid        NOT NULL,
    created_at         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_catin_screening_episode ON catin_screening (episode_of_care_id, screened_at DESC);

ALTER TABLE immunization
    ADD COLUMN episode_of_care_id uuid REFERENCES episode_of_care (id);
CREATE INDEX idx_immunization_episode ON immunization (episode_of_care_id, occurrence_date_time) WHERE deleted_at IS NULL;
