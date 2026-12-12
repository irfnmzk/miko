package store

import (
	"context"
	"fmt"
	"time"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type Message struct {
	ID        string
	SessionID string
	Role      Role
	Text      string
	CreatedAt time.Time
}

func (store *Store) AddMessage(ctx context.Context, message Message) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO messages (id, session_id, role, text, created_at) VALUES (?, ?, ?, ?, ?)`,
		message.ID, message.SessionID, string(message.Role), message.Text, formatTime(message.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("add message to session %s: %w", message.SessionID, err)
	}
	return nil
}

func (store *Store) Messages(ctx context.Context, sessionID string) ([]Message, error) {
	rows, err := store.database.QueryContext(ctx,
		`SELECT id, session_id, role, text, created_at FROM messages WHERE session_id = ? ORDER BY created_at, rowid`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list messages of session %s: %w", sessionID, err)
	}
	defer rows.Close()
	messages := []Message{}
	for rows.Next() {
		var message Message
		var role, createdAt string
		if err := rows.Scan(&message.ID, &message.SessionID, &role, &message.Text, &createdAt); err != nil {
			return nil, fmt.Errorf("read message row: %w", err)
		}
		message.Role = Role(role)
		message.CreatedAt = parseTime(createdAt)
		messages = append(messages, message)
	}
	return messages, rows.Err()
}
