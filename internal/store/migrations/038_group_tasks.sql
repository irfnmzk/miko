CREATE TABLE bot_tasks_grouped (
    id TEXT PRIMARY KEY,
    bot_id TEXT REFERENCES bots (id) ON DELETE CASCADE,
    group_id TEXT REFERENCES groups (id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL,
    wake_at TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    CHECK (bot_id IS NOT NULL OR group_id IS NOT NULL)
);

INSERT INTO bot_tasks_grouped (id, bot_id, group_id, title, notes, status, wake_at, created_at, updated_at)
SELECT id, bot_id, NULL, title, notes, status, wake_at, created_at, updated_at FROM bot_tasks;

DROP TABLE bot_tasks;
ALTER TABLE bot_tasks_grouped RENAME TO bot_tasks;
CREATE INDEX bot_tasks_by_bot ON bot_tasks (bot_id, status);
CREATE INDEX bot_tasks_by_group ON bot_tasks (group_id, status);
