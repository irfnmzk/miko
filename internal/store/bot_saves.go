package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type BotSave struct {
	BotID      string
	SaveNumber int
	Bytes      int64
	Files      int
	SavedAt    time.Time
	Error      string
}

func (store *Store) BotSave(ctx context.Context, botID string) (BotSave, error) {
	var save BotSave
	var savedAt string
	err := store.database.QueryRowContext(ctx,
		`SELECT bot_id, save_number, bytes, files, saved_at, error FROM bot_saves WHERE bot_id = ?`, botID,
	).Scan(&save.BotID, &save.SaveNumber, &save.Bytes, &save.Files, &savedAt, &save.Error)
	if errors.Is(err, sql.ErrNoRows) {
		return BotSave{BotID: botID}, nil
	}
	if err != nil {
		return BotSave{}, fmt.Errorf("read the save of bot %s: %w", botID, err)
	}
	save.SavedAt = parseTime(savedAt)
	return save, nil
}

func (store *Store) RecordBotSave(ctx context.Context, save BotSave) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO bot_saves (bot_id, save_number, bytes, files, saved_at, error) VALUES (?, ?, ?, ?, ?, '')
		ON CONFLICT (bot_id) DO UPDATE SET save_number = excluded.save_number, bytes = excluded.bytes, files = excluded.files, saved_at = excluded.saved_at, error = ''`,
		save.BotID, save.SaveNumber, save.Bytes, save.Files, formatTime(save.SavedAt))
	if err != nil {
		return fmt.Errorf("record the save of bot %s: %w", save.BotID, err)
	}
	return nil
}

func (store *Store) RecordBotSaveError(ctx context.Context, botID string, message string) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO bot_saves (bot_id, error) VALUES (?, ?) ON CONFLICT (bot_id) DO UPDATE SET error = excluded.error`,
		botID, message)
	if err != nil {
		return fmt.Errorf("record the save error of bot %s: %w", botID, err)
	}
	return nil
}

func (store *Store) MemberStorageBytes(ctx context.Context, memberID string) (int64, error) {
	var total int64
	err := store.database.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(bot_saves.bytes), 0) FROM bot_saves JOIN bots ON bots.id = bot_saves.bot_id WHERE bots.owner_id = ?`, memberID,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("sum the saved homes of %s: %w", memberID, err)
	}
	return total, nil
}

func (store *Store) BotsWithComputerNeverSaved(ctx context.Context) ([]string, error) {
	rows, err := store.database.QueryContext(ctx,
		`SELECT id FROM bots WHERE archived_at = '' AND computer_id != '' AND id NOT IN (SELECT bot_id FROM bot_saves WHERE save_number > 0)`)
	if err != nil {
		return nil, fmt.Errorf("list bots never saved: %w", err)
	}
	defer rows.Close()
	botIDs := []string{}
	for rows.Next() {
		var botID string
		if err := rows.Scan(&botID); err != nil {
			return nil, fmt.Errorf("read bot never saved: %w", err)
		}
		botIDs = append(botIDs, botID)
	}
	return botIDs, rows.Err()
}
