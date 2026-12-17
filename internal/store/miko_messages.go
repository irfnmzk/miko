package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type MikoSession struct {
	ID        string
	Model     string
	CreatedAt time.Time
}

func (store *Store) CreateMikoSession(ctx context.Context, session MikoSession) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO miko_sessions (id, model, created_at) VALUES (?, ?, ?)`, session.ID, session.Model, formatTime(session.CreatedAt))
	if err != nil {
		return fmt.Errorf("create miko session: %w", err)
	}
	return nil
}

func (store *Store) MikoSession(ctx context.Context, id string) (MikoSession, error) {
	var session MikoSession
	var createdAt string
	err := store.database.QueryRowContext(ctx,
		`SELECT id, model, created_at FROM miko_sessions WHERE id = ?`, id).Scan(&session.ID, &session.Model, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return MikoSession{}, ErrNotFound
	}
	if err != nil {
		return MikoSession{}, fmt.Errorf("read miko session %s: %w", id, err)
	}
	session.CreatedAt = parseTime(createdAt)
	return session, nil
}

func (store *Store) SetMikoSessionModel(ctx context.Context, id string, model string) error {
	result, err := store.database.ExecContext(ctx, `UPDATE miko_sessions SET model = ? WHERE id = ?`, model, id)
	if err != nil {
		return fmt.Errorf("set miko session model: %w", err)
	}
	return requireChange(result)
}

func (store *Store) MikoMessages(ctx context.Context, sessionID string) ([]string, error) {
	rows, err := store.database.QueryContext(ctx,
		`SELECT message FROM miko_messages WHERE session_id = ? ORDER BY position`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("list miko messages: %w", err)
	}
	defer rows.Close()
	messages := []string{}
	for rows.Next() {
		var message string
		if err := rows.Scan(&message); err != nil {
			return nil, fmt.Errorf("read miko message row: %w", err)
		}
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

func (store *Store) AppendMikoMessages(ctx context.Context, sessionID string, messages []string) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin appending miko messages: %w", err)
	}
	defer transaction.Rollback()
	var next int
	err = transaction.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), -1) + 1 FROM miko_messages WHERE session_id = ?`, sessionID).Scan(&next)
	if err != nil {
		return fmt.Errorf("find next miko message position: %w", err)
	}
	for offset, message := range messages {
		_, err := transaction.ExecContext(ctx,
			`INSERT INTO miko_messages (session_id, position, message) VALUES (?, ?, ?)`, sessionID, next+offset, message)
		if err != nil {
			return fmt.Errorf("save miko message: %w", err)
		}
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit miko messages: %w", err)
	}
	return nil
}

func (store *Store) ReplaceMikoMessages(ctx context.Context, sessionID string, messages []string) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin replacing miko messages: %w", err)
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(ctx, `DELETE FROM miko_messages WHERE session_id = ?`, sessionID); err != nil {
		return fmt.Errorf("clear miko messages: %w", err)
	}
	for position, message := range messages {
		_, err := transaction.ExecContext(ctx,
			`INSERT INTO miko_messages (session_id, position, message) VALUES (?, ?, ?)`, sessionID, position, message)
		if err != nil {
			return fmt.Errorf("save miko message: %w", err)
		}
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit miko messages: %w", err)
	}
	return nil
}
