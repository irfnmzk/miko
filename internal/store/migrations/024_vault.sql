CREATE TABLE secrets (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    name TEXT NOT NULL,
    site TEXT NOT NULL DEFAULT '',
    fields TEXT NOT NULL,
    ciphertext BLOB NOT NULL,
    last_used_at TEXT NOT NULL DEFAULT '',
    last_used_by TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE (owner_id, name)
);

CREATE TABLE secret_uses (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    secret_id TEXT NOT NULL REFERENCES secrets (id) ON DELETE CASCADE,
    secret_name TEXT NOT NULL,
    bot_id TEXT NOT NULL,
    kind TEXT NOT NULL,
    approval TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE INDEX secret_uses_by_owner ON secret_uses (owner_id, created_at);

CREATE TABLE bot_secret_access (
    bot_id TEXT PRIMARY KEY REFERENCES bots (id) ON DELETE CASCADE,
    always_allow INTEGER NOT NULL DEFAULT 0
);
