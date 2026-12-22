CREATE TEMP TABLE removed_group_sessions AS
SELECT session_id FROM groups;
CREATE TEMP TABLE removed_group_thread_sessions AS
SELECT threads.session_id FROM threads JOIN bot_tasks ON bot_tasks.id = threads.task_id WHERE bot_tasks.group_id IS NOT NULL;

DELETE FROM items WHERE session_id IN (
    SELECT session_id FROM removed_group_sessions
    UNION
    SELECT session_id FROM removed_group_thread_sessions
);
DELETE FROM turn_costs WHERE session_id IN (
    SELECT session_id FROM removed_group_sessions
    UNION
    SELECT session_id FROM removed_group_thread_sessions
);
DELETE FROM threads WHERE task_id IN (SELECT id FROM bot_tasks WHERE group_id IS NOT NULL);
DELETE FROM bot_tasks WHERE group_id IS NOT NULL;
DELETE FROM groups;
DELETE FROM sessions WHERE id IN (
    SELECT session_id FROM removed_group_sessions
    UNION
    SELECT session_id FROM removed_group_thread_sessions
);

DROP TABLE removed_group_thread_sessions;
DROP TABLE removed_group_sessions;

DROP TABLE IF EXISTS group_people;
DROP TABLE IF EXISTS group_members;
DROP TABLE IF EXISTS group_cursors;
DROP TABLE IF EXISTS groups;

DROP INDEX IF EXISTS bot_tasks_by_group;
CREATE TABLE bot_tasks_without_groups (
    id TEXT PRIMARY KEY,
    bot_id TEXT REFERENCES bots (id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    summary TEXT NOT NULL DEFAULT '',
    branch TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL,
    wake_at TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    CHECK (bot_id IS NOT NULL)
);

INSERT INTO bot_tasks_without_groups (id, bot_id, title, notes, summary, branch, status, wake_at, created_at, updated_at)
SELECT id, bot_id, title, notes, summary, branch, status, wake_at, created_at, updated_at FROM bot_tasks;

DROP TABLE bot_tasks;
ALTER TABLE bot_tasks_without_groups RENAME TO bot_tasks;
CREATE INDEX bot_tasks_by_bot ON bot_tasks (bot_id, status);

CREATE TABLE turn_costs_without_groups (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id TEXT NOT NULL,
    bot_id TEXT NOT NULL DEFAULT '',
    member_id TEXT NOT NULL DEFAULT '',
    amount REAL NOT NULL,
    created_at TEXT NOT NULL,
    harness_id TEXT NOT NULL DEFAULT 'kiro',
    unit TEXT NOT NULL DEFAULT 'credits'
);

INSERT INTO turn_costs_without_groups (id, session_id, bot_id, member_id, amount, created_at, harness_id, unit)
SELECT id, session_id, bot_id, member_id, amount, created_at, harness_id, unit FROM turn_costs;

DROP TABLE turn_costs;
ALTER TABLE turn_costs_without_groups RENAME TO turn_costs;
CREATE INDEX turn_costs_by_time ON turn_costs (created_at);
CREATE INDEX turn_costs_by_member ON turn_costs (member_id, created_at);
