CREATE TABLE members (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL DEFAULT '',
    role TEXT NOT NULL,
    credit_limit REAL NOT NULL DEFAULT 0,
    bot_limit INTEGER NOT NULL DEFAULT 5,
    cpu_limit REAL NOT NULL DEFAULT 2,
    memory_limit_mb INTEGER NOT NULL DEFAULT 4096,
    computer_limit INTEGER NOT NULL DEFAULT 1,
    removed_at TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE workspace_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE group_people (
    group_id TEXT NOT NULL REFERENCES groups (id) ON DELETE CASCADE,
    member_id TEXT NOT NULL REFERENCES members (id) ON DELETE CASCADE,
    section_id TEXT NOT NULL DEFAULT '',
    pinned INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (group_id, member_id)
);

CREATE INDEX group_people_by_member ON group_people (member_id);

INSERT INTO members (id, name, role, created_at, updated_at)
SELECT 'owner', '', 'owner', strftime('%Y-%m-%dT%H:%M:%fZ', 'now'), strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
WHERE EXISTS (SELECT 1 FROM auth_sessions) OR EXISTS (SELECT 1 FROM bots) OR EXISTS (SELECT 1 FROM groups);

ALTER TABLE auth_sessions ADD COLUMN member_id TEXT NOT NULL DEFAULT '';
UPDATE auth_sessions SET member_id = 'owner';

DELETE FROM pairing_codes;
ALTER TABLE pairing_codes ADD COLUMN member_id TEXT NOT NULL DEFAULT '';
ALTER TABLE pairing_codes ADD COLUMN role TEXT NOT NULL DEFAULT '';

ALTER TABLE bots ADD COLUMN owner_id TEXT NOT NULL DEFAULT '';
UPDATE bots SET owner_id = 'owner';
CREATE INDEX bots_by_owner ON bots (owner_id);

ALTER TABLE groups ADD COLUMN owner_id TEXT NOT NULL DEFAULT '';
UPDATE groups SET owner_id = 'owner';
INSERT INTO group_people (group_id, member_id, section_id, pinned) SELECT id, 'owner', section_id, pinned FROM groups;

ALTER TABLE sections ADD COLUMN owner_id TEXT NOT NULL DEFAULT '';
UPDATE sections SET owner_id = 'owner';

ALTER TABLE computers ADD COLUMN owner_id TEXT NOT NULL DEFAULT '';
ALTER TABLE computers ADD COLUMN archived_at TEXT NOT NULL DEFAULT '';
UPDATE computers SET owner_id = 'owner' WHERE EXISTS (SELECT 1 FROM members WHERE id = 'owner');

ALTER TABLE turn_costs ADD COLUMN member_id TEXT NOT NULL DEFAULT '';
UPDATE turn_costs SET member_id = 'owner';
CREATE INDEX turn_costs_by_member ON turn_costs (member_id, created_at);

CREATE TABLE connections_owned (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL DEFAULT '',
    name TEXT NOT NULL,
    title TEXT NOT NULL,
    url TEXT NOT NULL,
    icon TEXT NOT NULL DEFAULT '',
    website TEXT NOT NULL DEFAULT '',
    auth_kind TEXT NOT NULL,
    status TEXT NOT NULL,
    last_error TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE (owner_id, name),
    UNIQUE (owner_id, url)
);

CREATE TABLE connection_secrets_owned (
    connection_id TEXT PRIMARY KEY REFERENCES connections_owned (id) ON DELETE CASCADE,
    ciphertext BLOB NOT NULL
);

CREATE TABLE connection_tools_owned (
    connection_id TEXT NOT NULL REFERENCES connections_owned (id) ON DELETE CASCADE,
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

CREATE TABLE bot_connections_owned (
    bot_id TEXT NOT NULL REFERENCES bots (id) ON DELETE CASCADE,
    connection_id TEXT NOT NULL REFERENCES connections_owned (id) ON DELETE CASCADE,
    PRIMARY KEY (bot_id, connection_id)
);

INSERT INTO connections_owned (id, owner_id, name, title, url, icon, website, auth_kind, status, last_error, created_at, updated_at)
SELECT id, 'owner', name, title, url, icon, website, auth_kind, status, last_error, created_at, updated_at FROM connections;
INSERT INTO connection_secrets_owned SELECT connection_id, ciphertext FROM connection_secrets;
INSERT INTO connection_tools_owned SELECT connection_id, name, title, description, input_schema, description_hash, write_looking, rule, changed FROM connection_tools;
INSERT INTO bot_connections_owned SELECT bot_id, connection_id FROM bot_connections;

DROP TABLE bot_connections;
DROP TABLE connection_tools;
DROP TABLE connection_secrets;
DROP TABLE connections;

ALTER TABLE connections_owned RENAME TO connections;
ALTER TABLE connection_secrets_owned RENAME TO connection_secrets;
ALTER TABLE connection_tools_owned RENAME TO connection_tools;
ALTER TABLE bot_connections_owned RENAME TO bot_connections;

CREATE INDEX connections_by_owner ON connections (owner_id);
