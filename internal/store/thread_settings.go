package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type ThreadSettings struct {
	AskFirst       bool
	MaxOpen        int
	CloseReadyDays int
}

func DefaultThreadSettings() ThreadSettings {
	return ThreadSettings{AskFirst: false, MaxOpen: 3, CloseReadyDays: 7}
}

func (store *Store) ThreadSettings(ctx context.Context, botID string) (ThreadSettings, error) {
	var settings ThreadSettings
	err := store.database.QueryRowContext(ctx,
		`SELECT ask_first, max_open, close_ready_days FROM bot_thread_settings WHERE bot_id = ?`, botID,
	).Scan(&settings.AskFirst, &settings.MaxOpen, &settings.CloseReadyDays)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultThreadSettings(), nil
	}
	if err != nil {
		return ThreadSettings{}, fmt.Errorf("read thread settings of bot %s: %w", botID, err)
	}
	return settings, nil
}

func (store *Store) SaveThreadSettings(ctx context.Context, botID string, settings ThreadSettings) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO bot_thread_settings (bot_id, ask_first, max_open, close_ready_days) VALUES (?, ?, ?, ?)
		 ON CONFLICT (bot_id) DO UPDATE SET ask_first = excluded.ask_first, max_open = excluded.max_open, close_ready_days = excluded.close_ready_days`,
		botID, settings.AskFirst, settings.MaxOpen, settings.CloseReadyDays)
	if err != nil {
		return fmt.Errorf("save thread settings of bot %s: %w", botID, err)
	}
	return nil
}
