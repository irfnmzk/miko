CREATE TABLE connections (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    url TEXT NOT NULL UNIQUE,
    icon TEXT NOT NULL DEFAULT '',
    website TEXT NOT NULL DEFAULT '',
    auth_kind TEXT NOT NULL,
    status TEXT NOT NULL,
    last_error TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE connection_secrets (
    connection_id TEXT PRIMARY KEY REFERENCES connections (id) ON DELETE CASCADE,
    ciphertext BLOB NOT NULL
);

CREATE TABLE connection_tools (
    connection_id TEXT NOT NULL REFERENCES connections (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    input_schema TEXT NOT NULL,
    description_hash TEXT NOT NULL,
    write_looking INTEGER NOT NULL,
    rule TEXT NOT NULL,
    changed INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (connection_id, name)
);

CREATE TABLE bot_connections (
    bot_id TEXT NOT NULL REFERENCES bots (id) ON DELETE CASCADE,
    connection_id TEXT NOT NULL REFERENCES connections (id) ON DELETE CASCADE,
    PRIMARY KEY (bot_id, connection_id)
);

CREATE TABLE connection_proposals (
    id TEXT PRIMARY KEY,
    bot_id TEXT NOT NULL REFERENCES bots (id) ON DELETE CASCADE,
    item_id TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL,
    url TEXT NOT NULL,
    connection_id TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL,
    icon TEXT NOT NULL DEFAULT '',
    auth_kind TEXT NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    found_at TEXT NOT NULL DEFAULT '',
    state TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX connection_proposals_by_bot ON connection_proposals (bot_id, state);
