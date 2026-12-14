DELETE FROM sessions WHERE location IN ('scratch', 'folder', 'worktree');

DROP TABLE projects;

ALTER TABLE sessions DROP COLUMN project_id;
ALTER TABLE sessions DROP COLUMN branch;
ALTER TABLE sessions DROP COLUMN base_branch;
