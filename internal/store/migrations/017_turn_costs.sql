CREATE TABLE turn_costs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id TEXT NOT NULL,
    bot_id TEXT NOT NULL DEFAULT '',
    group_id TEXT NOT NULL DEFAULT '',
    credits REAL NOT NULL,
    created_at TEXT NOT NULL
);

CREATE INDEX turn_costs_by_time ON turn_costs (created_at);
