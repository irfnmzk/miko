CREATE TABLE bots (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    picture_shape TEXT NOT NULL DEFAULT '',
    picture_color TEXT NOT NULL DEFAULT '',
    label TEXT NOT NULL DEFAULT '',
    session_id TEXT NOT NULL REFERENCES sessions (id),
    pinned INTEGER NOT NULL DEFAULT 0,
    hidden INTEGER NOT NULL DEFAULT 0,
    archived_at TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE bot_jobs (
    bot_id TEXT NOT NULL REFERENCES bots (id) ON DELETE CASCADE,
    version INTEGER NOT NULL,
    text TEXT NOT NULL,
    source TEXT NOT NULL,
    created_at TEXT NOT NULL,
    PRIMARY KEY (bot_id, version)
);

ALTER TABLE sessions ADD COLUMN bot_id TEXT NOT NULL DEFAULT '';
