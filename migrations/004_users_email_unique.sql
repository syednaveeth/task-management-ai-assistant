DROP INDEX IF EXISTS idx_users_name_lower;

CREATE INDEX IF NOT EXISTS idx_users_name_lookup ON users (LOWER(TRIM(name)));

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_lower
    ON users (LOWER(TRIM(email)))
    WHERE TRIM(email) <> '';
