CREATE TABLE model_endpoints (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    base_url TEXT NOT NULL,
    sealed_key BLOB,
    models_checked_at TEXT NOT NULL DEFAULT '',
    problem TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE TABLE endpoint_models (
    endpoint_id TEXT NOT NULL REFERENCES model_endpoints (id) ON DELETE CASCADE,
    model_id TEXT NOT NULL,
    name TEXT NOT NULL,
    vendor TEXT NOT NULL DEFAULT '',
    context_length INTEGER NOT NULL DEFAULT 0,
    input_price REAL NOT NULL DEFAULT 0,
    output_price REAL NOT NULL DEFAULT 0,
    tools INTEGER NOT NULL DEFAULT 1,
    images INTEGER NOT NULL DEFAULT 0,
    pinned INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (endpoint_id, model_id)
);

CREATE TABLE miko_sessions (
    id TEXT PRIMARY KEY,
    model TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE TABLE miko_messages (
    session_id TEXT NOT NULL REFERENCES miko_sessions (id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    message TEXT NOT NULL,
    PRIMARY KEY (session_id, position)
);

ALTER TABLE turn_costs RENAME COLUMN credits TO amount;
ALTER TABLE turn_costs ADD COLUMN harness_id TEXT NOT NULL DEFAULT 'kiro';
ALTER TABLE turn_costs ADD COLUMN unit TEXT NOT NULL DEFAULT 'credits';

ALTER TABLE members ADD COLUMN dollar_limit REAL NOT NULL DEFAULT 0;

UPDATE sessions SET harness = 'kiro' WHERE harness = '';
