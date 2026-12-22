CREATE TABLE bot_shares (
    bot_id TEXT NOT NULL REFERENCES bots (id) ON DELETE CASCADE,
    member_id TEXT NOT NULL,
    PRIMARY KEY (bot_id, member_id)
);

CREATE INDEX bot_shares_by_member ON bot_shares (member_id);
