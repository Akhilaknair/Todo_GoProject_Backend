
ALTER TABLE IF EXISTS todos
    ADD COLUMN IF NOT EXISTS archived_at timestamptz;


CREATE UNIQUE INDEX IF NOT EXISTS idx_todos_active
    ON todos(user_id, title)
    WHERE archived_at IS NULL;

ALTER TABLE IF EXISTS user_session
    ADD COLUMN IF NOT EXISTS archived_at timestamptz;

