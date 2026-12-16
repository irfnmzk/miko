CREATE TABLE machines (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    kind TEXT NOT NULL,
    host TEXT NOT NULL DEFAULT '',
    port INTEGER NOT NULL DEFAULT 22,
    username TEXT NOT NULL DEFAULT '',
    host_key TEXT NOT NULL DEFAULT '',
    runtime TEXT NOT NULL DEFAULT 'docker',
    cpus REAL NOT NULL DEFAULT 0,
    memory_mb INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

INSERT INTO machines (id, name, kind, host, port, username, host_key, runtime, created_at, updated_at)
SELECT
    CASE kind WHEN 'built-in' THEN 'local' ELSE 'm-' || id END,
    name,
    CASE kind WHEN 'built-in' THEN 'local' ELSE 'ssh' END,
    host, port, username, host_key, runtime, created_at, updated_at
FROM computers
WHERE kind IN ('built-in', 'ssh');

CREATE TABLE computers_split (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    machine_id TEXT NOT NULL DEFAULT '',
    cpus REAL NOT NULL DEFAULT 0,
    memory_mb INTEGER NOT NULL DEFAULT 0,
    host_key TEXT NOT NULL DEFAULT '',
    token_hash TEXT NOT NULL DEFAULT '',
    join_hash TEXT NOT NULL DEFAULT '',
    join_expires_at TEXT NOT NULL DEFAULT '',
    agent_image TEXT NOT NULL DEFAULT '',
    released_at TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

INSERT INTO computers_split (id, name, machine_id, cpus, memory_mb, created_at, updated_at)
SELECT
    id,
    CASE kind WHEN 'built-in' THEN 'main' ELSE name END,
    CASE kind WHEN 'built-in' THEN 'local' WHEN 'ssh' THEN 'm-' || id ELSE '' END,
    0,
    CASE kind WHEN 'device' THEN 0 ELSE 4096 END,
    created_at, updated_at
FROM computers;

DROP TABLE computers;

ALTER TABLE computers_split RENAME TO computers;

CREATE INDEX computers_by_machine ON computers (machine_id);

CREATE TABLE computer_requests (
    id TEXT PRIMARY KEY,
    bot_id TEXT NOT NULL REFERENCES bots (id) ON DELETE CASCADE,
    item_id TEXT NOT NULL DEFAULT '',
    action TEXT NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    machine_id TEXT NOT NULL DEFAULT '',
    computer_id TEXT NOT NULL DEFAULT '',
    cpus REAL NOT NULL DEFAULT 0,
    memory_mb INTEGER NOT NULL DEFAULT 0,
    state TEXT NOT NULL,
    error TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX computer_requests_by_bot ON computer_requests (bot_id, state);
