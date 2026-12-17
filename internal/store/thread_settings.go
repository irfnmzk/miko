package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type ThreadSettings struct {
	CloseWaitingDays int
}

func DefaultThreadSettings() ThreadSettings {
	return ThreadSettings{CloseWaitingDays: 7}
}

func (store *Store) ThreadSettings(ctx context.Context, botID string) (ThreadSettings, error) {
	var settings ThreadSettings
	err := store.database.QueryRowContext(ctx,
		`SELECT close_waiting_days FROM bot_thread_settings WHERE bot_id = ?`, botID,
	).Scan(&settings.CloseWaitingDays)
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
		`INSERT INTO bot_thread_settings (bot_id, close_waiting_days) VALUES (?, ?)
		 ON CONFLICT (bot_id) DO UPDATE SET close_waiting_days = excluded.close_waiting_days`,
		botID, settings.CloseWaitingDays)
	if err != nil {
		return fmt.Errorf("save thread settings of bot %s: %w", botID, err)
	}
	return nil
}
