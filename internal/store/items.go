package store

import (
	"context"
	"fmt"
	"time"
)

type ItemKind string

const (
	ItemMessage  ItemKind = "message"
	ItemThought  ItemKind = "thought"
	ItemToolCall ItemKind = "tool_call"
	ItemPlan     ItemKind = "plan"
	ItemNotice   ItemKind = "notice"
	ItemError    ItemKind = "error"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type Item struct {
	ID        string
	SessionID string
	Kind      ItemKind
	Role      Role
	Text      string
	Payload   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (store *Store) AddItem(ctx context.Context, item Item) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO items (id, session_id, kind, role, text, payload, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.SessionID, string(item.Kind), string(item.Role), item.Text, item.Payload,
		formatTime(item.CreatedAt), formatTime(item.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("add item to session %s: %w", item.SessionID, err)
	}
	return nil
}

func (store *Store) UpdateItem(ctx context.Context, item Item) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE items SET text = ?, payload = ?, updated_at = ? WHERE id = ?`,
		item.Text, item.Payload, formatTime(item.UpdatedAt), item.ID,
	)
	if err != nil {
		return fmt.Errorf("update item %s: %w", item.ID, err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update item %s: %w", item.ID, err)
	}
	if changed == 0 {
		return ErrNotFound
	}
	return nil
}

func (store *Store) Items(ctx context.Context, sessionID string) ([]Item, error) {
	rows, err := store.database.QueryContext(ctx,
		`SELECT id, session_id, kind, role, text, payload, created_at, updated_at FROM items WHERE session_id = ? ORDER BY rowid`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list items of session %s: %w", sessionID, err)
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		var item Item
		var kind, role, createdAt, updatedAt string
		if err := rows.Scan(&item.ID, &item.SessionID, &kind, &role, &item.Text, &item.Payload, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("read item row: %w", err)
		}
		item.Kind = ItemKind(kind)
		item.Role = Role(role)
		item.CreatedAt = parseTime(createdAt)
		item.UpdatedAt = parseTime(updatedAt)
		items = append(items, item)
	}
	return items, rows.Err()
}
