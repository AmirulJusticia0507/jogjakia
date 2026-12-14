ALTER TABLE verification_submissions
    ADD COLUMN residence_village_code text REFERENCES wilayah (kode) ON UPDATE CASCADE ON DELETE RESTRICT;

CREATE INDEX idx_verification_submissions_residence_village
    ON verification_submissions (residence_village_code)
    WHERE residence_village_code IS NOT NULL;
