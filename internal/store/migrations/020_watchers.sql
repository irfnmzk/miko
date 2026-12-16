CREATE TABLE watchers (
    id TEXT PRIMARY KEY,
    bot_id TEXT NOT NULL REFERENCES bots (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    tool TEXT NOT NULL,
    arguments TEXT NOT NULL DEFAULT '{}',
    items_path TEXT NOT NULL DEFAULT '',
    key_path TEXT NOT NULL DEFAULT '',
    watch_paths TEXT NOT NULL DEFAULT '[]',
    every_seconds INTEGER NOT NULL,
    window TEXT NOT NULL DEFAULT '{}',
    instruction TEXT NOT NULL,
    seen TEXT NOT NULL DEFAULT '[]',
    paused INTEGER NOT NULL DEFAULT 0,
    paused_reason TEXT NOT NULL DEFAULT '',
    failures INTEGER NOT NULL DEFAULT 0,
    last_error TEXT NOT NULL DEFAULT '',
    last_checked_at TEXT NOT NULL DEFAULT '',
    next_check_at TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX watchers_by_bot ON watchers (bot_id);

CREATE TABLE watcher_runs (
    id TEXT PRIMARY KEY,
    watcher_id TEXT NOT NULL,
    bot_id TEXT NOT NULL,
    watcher_name TEXT NOT NULL,
    session_id TEXT NOT NULL DEFAULT '',
    events INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL,
    result TEXT NOT NULL DEFAULT '',
    delivered INTEGER NOT NULL DEFAULT 0,
    started_at TEXT NOT NULL,
    finished_at TEXT NOT NULL DEFAULT ''
);

CREATE INDEX watcher_runs_by_watcher ON watcher_runs (watcher_id, started_at);
CREATE INDEX watcher_runs_by_bot ON watcher_runs (bot_id, delivered);
