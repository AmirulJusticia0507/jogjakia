ALTER TABLE users DROP CONSTRAINT IF EXISTS users_check;

ALTER TABLE users
    ADD CONSTRAINT users_auth_subject_kind_check CHECK (
        (user_type = 'ASN_DIY' AND sso_subject IS NOT NULL AND keycloak_subject IS NULL) OR
        (user_type = 'NON_ASN' AND keycloak_subject IS NOT NULL AND sso_subject IS NULL)
    );
