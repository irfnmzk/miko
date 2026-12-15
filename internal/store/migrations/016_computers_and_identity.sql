CREATE TABLE bot_identity (
    bot_id TEXT NOT NULL REFERENCES bots (id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    version INTEGER NOT NULL,
    text TEXT NOT NULL,
    source TEXT NOT NULL,
    created_at TEXT NOT NULL,
    PRIMARY KEY (bot_id, kind, version)
);

ALTER TABLE bots ADD COLUMN identity_imported INTEGER NOT NULL DEFAULT 0;

CREATE TABLE computers (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    kind TEXT NOT NULL,
    host TEXT NOT NULL DEFAULT '',
    port INTEGER NOT NULL DEFAULT 22,
    username TEXT NOT NULL DEFAULT '',
    host_key TEXT NOT NULL DEFAULT '',
    runtime TEXT NOT NULL DEFAULT 'docker',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

INSERT INTO computers (id, name, kind, created_at, updated_at)
VALUES ('built-in', 'This machine', 'built-in', strftime('%Y-%m-%dT%H:%M:%fZ', 'now'), strftime('%Y-%m-%dT%H:%M:%fZ', 'now'));

ALTER TABLE bots ADD COLUMN computer_id TEXT NOT NULL DEFAULT 'built-in';
