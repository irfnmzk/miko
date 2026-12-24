package store

import (
	"context"
	"database/sql"
	"fmt"
)

type BotPlace struct {
	Pinned    bool
	SectionID string
}

func (store *Store) TopBotPosition(ctx context.Context, ownerID string) (int, error) {
	var top int
	err := store.database.QueryRowContext(ctx,
		`SELECT COALESCE(MIN(position), 0) - 1 FROM bots WHERE owner_id = ? AND archived_at = ''`, ownerID,
	).Scan(&top)
	if err != nil {
		return 0, fmt.Errorf("read top bot position: %w", err)
	}
	return top, nil
}

func (store *Store) OrderBots(ctx context.Context, ownerID string, place BotPlace, botIDs []string) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin order bots: %w", err)
	}
	defer transaction.Rollback()
	for position, botID := range botIDs {
		if err := placeBot(ctx, transaction, ownerID, place, botID, position); err != nil {
			return err
		}
	}
	return transaction.Commit()
}

func placeBot(ctx context.Context, transaction *sql.Tx, ownerID string, place BotPlace, botID string, position int) error {
	query := `UPDATE bots SET position = ?, pinned = 0, section_id = ? WHERE id = ? AND owner_id = ? AND archived_at = ''`
	arguments := []any{position, place.SectionID, botID, ownerID}
	if place.Pinned {
		query = `UPDATE bots SET position = ?, pinned = 1 WHERE id = ? AND owner_id = ? AND archived_at = ''`
		arguments = []any{position, botID, ownerID}
	}
	result, err := transaction.ExecContext(ctx, query, arguments...)
	if err != nil {
		return fmt.Errorf("place bot %s: %w", botID, err)
	}
	return requireChange(result)
}
