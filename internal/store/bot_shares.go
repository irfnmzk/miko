package store

import (
	"context"
	"fmt"
)

const ShareEveryone = "*"

func (store *Store) BotHasShares(ctx context.Context, botID string) (bool, error) {
	var count int
	if err := store.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM bot_shares WHERE bot_id = ?`, botID).Scan(&count); err != nil {
		return false, fmt.Errorf("check shares for bot %s: %w", botID, err)
	}
	return count > 0, nil
}

func (store *Store) BotShares(ctx context.Context, botID string) ([]string, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT member_id FROM bot_shares WHERE bot_id = ? ORDER BY member_id`, botID)
	if err != nil {
		return nil, fmt.Errorf("list shares for bot %s: %w", botID, err)
	}
	defer rows.Close()
	members := []string{}
	for rows.Next() {
		var memberID string
		if err := rows.Scan(&memberID); err != nil {
			return nil, fmt.Errorf("read share for bot %s: %w", botID, err)
		}
		members = append(members, memberID)
	}
	return members, rows.Err()
}

func (store *Store) SetBotShares(ctx context.Context, botID string, memberIDs []string, everyone bool) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin sharing bot %s: %w", botID, err)
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(ctx, `DELETE FROM bot_shares WHERE bot_id = ?`, botID); err != nil {
		return fmt.Errorf("clear shares for bot %s: %w", botID, err)
	}
	if everyone {
		memberIDs = append(memberIDs, ShareEveryone)
	}
	for _, memberID := range memberIDs {
		if memberID == "" || memberID == ShareEveryone {
			continue
		}
		if _, err := transaction.ExecContext(ctx, `INSERT INTO bot_shares (bot_id, member_id) VALUES (?, ?)`, botID, memberID); err != nil {
			return fmt.Errorf("share bot %s with %s: %w", botID, memberID, err)
		}
	}
	if everyone {
		if _, err := transaction.ExecContext(ctx, `INSERT INTO bot_shares (bot_id, member_id) VALUES (?, ?)`, botID, ShareEveryone); err != nil {
			return fmt.Errorf("share bot %s with everyone: %w", botID, err)
		}
	}
	return transaction.Commit()
}
