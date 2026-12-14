ALTER TABLE verification_submissions
    ADD COLUMN IF NOT EXISTS ktp_media_type TEXT,
    ADD COLUMN IF NOT EXISTS ktp_file_size BIGINT,
    ADD COLUMN IF NOT EXISTS result_verification_status TEXT;

ALTER TABLE verification_submissions
    DROP CONSTRAINT IF EXISTS verification_submissions_result_status_check;
ALTER TABLE verification_submissions
    ADD CONSTRAINT verification_submissions_result_status_check CHECK (
        result_verification_status IS NULL OR result_verification_status IN (
            'verified_registered_resident',
            'verified_unregistered_resident',
            'verified_registered_non_resident',
            'verified_unregistered_non_resident'
        )
    );

ALTER TABLE verification_submissions
    DROP CONSTRAINT IF EXISTS verification_submissions_review_check;
ALTER TABLE verification_submissions
    ADD CONSTRAINT verification_submissions_review_check CHECK (
        (status = 'pending'
            AND reviewed_by IS NULL
            AND reviewed_at IS NULL
            AND result_verification_status IS NULL) OR
        (status = 'approved'
            AND reviewed_by IS NOT NULL
            AND reviewed_at IS NOT NULL
            AND result_verification_status IS NOT NULL) OR
        (status = 'rejected'
            AND reviewed_by IS NOT NULL
            AND reviewed_at IS NOT NULL
            AND result_verification_status IS NULL)
    );

-- A user may have at most one pending submission and a NIK may only be
-- awaiting review once. Rejected submissions remain as history.
CREATE UNIQUE INDEX IF NOT EXISTS verification_submissions_one_pending_idx
    ON verification_submissions (user_id)
    WHERE status = 'pending';

CREATE UNIQUE INDEX IF NOT EXISTS verification_submissions_pending_nik_idx
    ON verification_submissions (nik)
    WHERE status = 'pending';

CREATE TABLE IF NOT EXISTS verification_document_access (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id UUID NOT NULL REFERENCES verification_submissions(id),
    user_id UUID NOT NULL REFERENCES users(id),
    accessed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS verification_document_access_submission_idx
    ON verification_document_access (submission_id, accessed_at DESC);
