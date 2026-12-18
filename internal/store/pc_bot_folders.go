package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (store *Store) PCBotFolder(ctx context.Context, computerID string, botID string) (string, error) {
	var folder string
	err := store.database.QueryRowContext(ctx,
		`SELECT folder FROM pc_bot_folders WHERE computer_id = ? AND bot_id = ?`, computerID, botID,
	).Scan(&folder)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("read the folder of bot %s on computer %s: %w", botID, computerID, err)
	}
	return folder, nil
}

func (store *Store) PCBotFolderNames(ctx context.Context, computerID string) ([]string, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT folder FROM pc_bot_folders WHERE computer_id = ?`, computerID)
	if err != nil {
		return nil, fmt.Errorf("list the bot folders on computer %s: %w", computerID, err)
	}
	defer rows.Close()
	folders := []string{}
	for rows.Next() {
		var folder string
		if err := rows.Scan(&folder); err != nil {
			return nil, fmt.Errorf("read a bot folder on computer %s: %w", computerID, err)
		}
		folders = append(folders, folder)
	}
	return folders, rows.Err()
}

func (store *Store) SavePCBotFolder(ctx context.Context, computerID string, botID string, folder string) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO pc_bot_folders (computer_id, bot_id, folder) VALUES (?, ?, ?)
		ON CONFLICT (computer_id, bot_id) DO UPDATE SET folder = excluded.folder`,
		computerID, botID, folder)
	if err != nil {
		return fmt.Errorf("save the folder of bot %s on computer %s: %w", botID, computerID, err)
	}
	return nil
}
