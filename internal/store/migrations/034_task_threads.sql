ALTER TABLE threads ADD COLUMN task_id TEXT NOT NULL DEFAULT '';
ALTER TABLE threads ADD COLUMN cleaned_at TEXT NOT NULL DEFAULT '';

UPDATE bot_tasks SET status = 'todo' WHERE status = 'open';

INSERT INTO bot_tasks (id, bot_id, title, notes, status, wake_at, created_at, updated_at)
SELECT substr(id, 1, 8), bot_id, title, '',
       CASE WHEN state IN ('open', 'ready') THEN 'working' ELSE 'done' END,
       '', created_at, updated_at
FROM threads;

UPDATE threads SET task_id = substr(id, 1, 8);
UPDATE threads SET cleaned_at = updated_at WHERE state = 'cleaned';
UPDATE threads SET reported_state = CASE
    WHEN reported_state IN ('open', 'ready') THEN 'working'
    WHEN reported_state IN ('finished', 'cleaned') THEN 'done'
    ELSE ''
END;

ALTER TABLE threads RENAME COLUMN reported_state TO reported_status;
ALTER TABLE threads DROP COLUMN state;
ALTER TABLE threads DROP COLUMN ready_at;
ALTER TABLE threads DROP COLUMN finished_at;

CREATE UNIQUE INDEX threads_task ON threads (task_id);

ALTER TABLE bot_thread_settings DROP COLUMN ask_first;
ALTER TABLE bot_thread_settings DROP COLUMN max_open;
ALTER TABLE bot_thread_settings RENAME COLUMN close_ready_days TO close_waiting_days;
