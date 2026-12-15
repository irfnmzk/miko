CREATE TABLE agent_accounts (
    id TEXT PRIMARY KEY,
    label TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL DEFAULT '',
    sealed_key BLOB NOT NULL,
    reserved INTEGER NOT NULL DEFAULT 0,
    plan TEXT NOT NULL DEFAULT '',
    used REAL NOT NULL DEFAULT 0,
    included REAL NOT NULL DEFAULT 0,
    percent REAL NOT NULL DEFAULT 0,
    resets_on TEXT NOT NULL DEFAULT '',
    checked_at TEXT NOT NULL DEFAULT '',
    problem TEXT NOT NULL DEFAULT '',
    exhausted_until TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE TABLE agent_account_owners (
    owner_id TEXT PRIMARY KEY,
    account_id TEXT NOT NULL REFERENCES agent_accounts (id) ON DELETE CASCADE
);
