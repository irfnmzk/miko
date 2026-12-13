CREATE TABLE items (
    id TEXT PRIMARY KEY,
    session_id TEXT NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT '',
    text TEXT NOT NULL DEFAULT '',
    payload TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX items_by_session ON items (session_id);

INSERT INTO items (id, session_id, kind, role, text, created_at, updated_at)
SELECT id, session_id, 'message', role, text, created_at, created_at
FROM messages
ORDER BY created_at, rowid;

DROP TABLE messages;

ALTER TABLE sessions ADD COLUMN turn_running INTEGER NOT NULL DEFAULT 0;
