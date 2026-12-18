CREATE TABLE pc_bot_folders (
    computer_id TEXT NOT NULL,
    bot_id TEXT NOT NULL,
    folder TEXT NOT NULL,
    PRIMARY KEY (computer_id, bot_id)
);
