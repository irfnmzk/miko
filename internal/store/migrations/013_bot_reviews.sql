CREATE TABLE bot_reviews (
    bot_id TEXT PRIMARY KEY REFERENCES bots (id) ON DELETE CASCADE,
    pending_turns INTEGER NOT NULL DEFAULT 0,
    reviewed_until TEXT NOT NULL DEFAULT ''
);
