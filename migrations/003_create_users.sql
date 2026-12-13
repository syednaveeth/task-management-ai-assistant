CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL CHECK (char_length(trim(name)) > 0),
    email VARCHAR(255) NOT NULL DEFAULT '',
    role VARCHAR(50) NOT NULL DEFAULT 'Member',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_name_lower ON users (LOWER(TRIM(name)));

CREATE OR REPLACE FUNCTION update_users_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_users_updated_at ON users;
CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_users_updated_at();

-- Seed default team members so task assignment has starter users.
INSERT INTO users (id, name, email, role)
VALUES
    ('22222222-2222-2222-2222-222222222201', 'John', 'john@sourcetrace.com', 'Engineer'),
    ('22222222-2222-2222-2222-222222222202', 'Priya', 'priya@sourcetrace.com', 'Security Lead'),
    ('22222222-2222-2222-2222-222222222203', 'Alex', 'alex@sourcetrace.com', 'Frontend Engineer')
ON CONFLICT DO NOTHING;

-- Backfill any existing task assignees into users so existing data is preserved.
INSERT INTO users (name)
SELECT DISTINCT TRIM(assigned_to)
FROM tasks
WHERE TRIM(assigned_to) <> ''
ON CONFLICT DO NOTHING;

ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS assigned_user_id UUID NULL REFERENCES users(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_tasks_assigned_user_id ON tasks (assigned_user_id);

UPDATE tasks t
SET assigned_user_id = u.id
FROM users u
WHERE t.assigned_user_id IS NULL
  AND TRIM(t.assigned_to) <> ''
  AND LOWER(TRIM(t.assigned_to)) = LOWER(TRIM(u.name));
