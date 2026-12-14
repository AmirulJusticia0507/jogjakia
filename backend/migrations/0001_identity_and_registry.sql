CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE regions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    level TEXT NOT NULL CHECK (level IN ('DIY', 'KABKOTA')),
    parent_id UUID REFERENCES regions(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((level = 'DIY' AND parent_id IS NULL) OR (level = 'KABKOTA' AND parent_id IS NOT NULL))
);

INSERT INTO regions (code, name, level) VALUES ('34', 'Daerah Istimewa Yogyakarta', 'DIY');
INSERT INTO regions (code, name, level, parent_id)
SELECT child.code, child.name, 'KABKOTA', parent.id
FROM (VALUES
    ('3401', 'Kabupaten Kulon Progo'),
    ('3402', 'Kabupaten Bantul'),
    ('3403', 'Kabupaten Gunungkidul'),
    ('3404', 'Kabupaten Sleman'),
    ('3471', 'Kota Yogyakarta')
) AS child(code, name)
CROSS JOIN regions parent
WHERE parent.code = '34';

CREATE TABLE facilities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code TEXT UNIQUE,
    name TEXT NOT NULL,
    facility_type TEXT NOT NULL,
    region_id UUID NOT NULL REFERENCES regions(id),
    address TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT UNIQUE,
    user_type TEXT NOT NULL CHECK (user_type IN ('ASN_DIY', 'NON_ASN')),
    sso_subject TEXT UNIQUE,
    sso_nip TEXT UNIQUE,
    keycloak_subject TEXT UNIQUE,
    nik TEXT UNIQUE,
    full_name TEXT NOT NULL,
    phone_number TEXT,
    dtsen_found BOOLEAN,
    dtsen_payload JSONB,
    ktp_file_key TEXT,
    verification_status TEXT NOT NULL DEFAULT 'unverified'
        CHECK (verification_status IN (
            'unverified', 'pending', 'verified_registered_resident',
            'verified_unregistered_resident', 'verified_registered_non_resident',
            'verified_unregistered_non_resident', 'rejected'
        )),
    verified_by UUID REFERENCES users(id),
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((user_type = 'ASN_DIY' AND sso_subject IS NOT NULL) OR user_type = 'NON_ASN'),
    CHECK ((verification_status LIKE 'verified_%' AND verified_by IS NOT NULL AND verified_at IS NOT NULL)
        OR verification_status NOT LIKE 'verified_%')
);

CREATE TABLE verification_submissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    nik TEXT NOT NULL,
    full_name TEXT NOT NULL,
    phone_number TEXT NOT NULL,
    dtsen_found BOOLEAN,
    dtsen_reference TEXT,
    ktp_file_key TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    reviewed_by UUID REFERENCES users(id),
    reviewed_at TIMESTAMPTZ,
    review_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((status = 'pending' AND reviewed_at IS NULL) OR status <> 'pending')
);

CREATE TABLE user_role_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    role_code TEXT NOT NULL CHECK (role_code IN ('kia.diy', 'kia.kabkota', 'kia.faskes', 'kia.nakes')),
    scope_region_id UUID REFERENCES regions(id),
    scope_facility_id UUID REFERENCES facilities(id),
    assigned_by UUID NOT NULL REFERENCES users(id),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (
        (role_code = 'kia.diy' AND scope_region_id IS NULL AND scope_facility_id IS NULL) OR
        (role_code = 'kia.kabkota' AND scope_region_id IS NOT NULL AND scope_facility_id IS NULL) OR
        (role_code IN ('kia.faskes', 'kia.nakes') AND scope_region_id IS NULL AND scope_facility_id IS NOT NULL)
    )
);

CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    session_hash BYTEA NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX user_role_assignments_active_unique
    ON user_role_assignments (user_id, role_code, COALESCE(scope_region_id, '00000000-0000-0000-0000-000000000000'::uuid), COALESCE(scope_facility_id, '00000000-0000-0000-0000-000000000000'::uuid))
    WHERE is_active;

CREATE INDEX verification_submissions_pending_idx ON verification_submissions (created_at) WHERE status = 'pending';
CREATE INDEX facilities_region_idx ON facilities (region_id) WHERE is_active;
CREATE INDEX user_sessions_user_idx ON user_sessions (user_id, expires_at) WHERE revoked_at IS NULL;
