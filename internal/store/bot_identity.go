package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Identity struct {
	BotID     string
	Kind      string
	Version   int
	Text      string
	Source    string
	CreatedAt time.Time
}

func (store *Store) CurrentIdentity(ctx context.Context, botID string, kind string) (Identity, bool, error) {
	identity := Identity{BotID: botID, Kind: kind}
	var createdAt string
	err := store.database.QueryRowContext(ctx,
		`SELECT version, text, source, created_at FROM bot_identity WHERE bot_id = ? AND kind = ? ORDER BY version DESC LIMIT 1`,
		botID, kind,
	).Scan(&identity.Version, &identity.Text, &identity.Source, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return identity, false, nil
	}
	if err != nil {
		return Identity{}, false, fmt.Errorf("read %s of bot %s: %w", kind, botID, err)
	}
	identity.CreatedAt = parseTime(createdAt)
	return identity, true, nil
}

func (store *Store) AddIdentity(ctx context.Context, botID string, kind string, text string, source string, at time.Time) (Identity, error) {
	identity := Identity{BotID: botID, Kind: kind, Text: text, Source: source, CreatedAt: at}
	err := store.database.QueryRowContext(ctx,
		`INSERT INTO bot_identity (bot_id, kind, version, text, source, created_at)
		 SELECT ?, ?, COALESCE(MAX(version), 0) + 1, ?, ?, ? FROM bot_identity WHERE bot_id = ? AND kind = ?
		 RETURNING version`,
		botID, kind, text, source, formatTime(at), botID, kind,
	).Scan(&identity.Version)
	if err != nil {
		return Identity{}, fmt.Errorf("save %s of bot %s: %w", kind, botID, err)
	}
	return identity, nil
}

func (store *Store) IdentityImported(ctx context.Context, botID string) (bool, error) {
	var imported bool
	err := store.database.QueryRowContext(ctx, `SELECT identity_imported FROM bots WHERE id = ?`, botID).Scan(&imported)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrNotFound
	}
	if err != nil {
		return false, fmt.Errorf("read identity import of bot %s: %w", botID, err)
	}
	return imported, nil
}

func (store *Store) MarkIdentityImported(ctx context.Context, botID string) error {
	if _, err := store.database.ExecContext(ctx, `UPDATE bots SET identity_imported = 1 WHERE id = ?`, botID); err != nil {
		return fmt.Errorf("mark identity import of bot %s: %w", botID, err)
	}
	return nil
}
