CREATE TABLE worktrees (
    bot_id TEXT NOT NULL,
    owner TEXT NOT NULL,
    repo TEXT NOT NULL,
    source TEXT NOT NULL,
    branch TEXT NOT NULL,
    base TEXT NOT NULL,
    path TEXT NOT NULL,
    created_at TEXT NOT NULL,
    PRIMARY KEY (bot_id, owner, repo)
);
