CREATE TABLE threads (
    id TEXT PRIMARY KEY,
    bot_id TEXT NOT NULL REFERENCES bots (id) ON DELETE CASCADE,
    session_id TEXT NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    state TEXT NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    started_by TEXT NOT NULL DEFAULT '',
    reported_state TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    ready_at TEXT NOT NULL DEFAULT '',
    finished_at TEXT NOT NULL DEFAULT '',
    nudged_at TEXT NOT NULL DEFAULT ''
);

CREATE INDEX threads_bot ON threads (bot_id);
CREATE UNIQUE INDEX threads_session ON threads (session_id);

CREATE TABLE bot_thread_settings (
    bot_id TEXT PRIMARY KEY REFERENCES bots (id) ON DELETE CASCADE,
    ask_first INTEGER NOT NULL DEFAULT 0,
    max_open INTEGER NOT NULL DEFAULT 3,
    close_ready_days INTEGER NOT NULL DEFAULT 7
);
