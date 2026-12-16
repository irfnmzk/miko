package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

const standingNameOf = `(CASE WHEN json_valid(payload) THEN coalesce(json_extract(payload, '$.routine'), json_extract(payload, '$.watcher'), '') ELSE '' END)`

const itemSelect = `SELECT id, session_id, kind, role, text, payload, created_at, updated_at FROM items`

func (store *Store) SearchMessages(ctx context.Context, sessionID string, words []string, limit int) ([]Item, error) {
	conditions := []string{"session_id = ?", "kind = ?"}
	arguments := []any{sessionID, string(ItemMessage)}
	for _, word := range words {
		pattern := "%" + escapeLike(word) + "%"
		conditions = append(conditions, `(text LIKE ? ESCAPE '\' OR `+standingNameOf+` LIKE ? ESCAPE '\')`)
		arguments = append(arguments, pattern, pattern)
	}
	arguments = append(arguments, limit)
	query := itemSelect + ` WHERE ` + strings.Join(conditions, " AND ") + ` ORDER BY rowid DESC LIMIT ?`
	return store.queryItems(ctx, query, arguments...)
}

func escapeLike(word string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(word)
}

func (store *Store) MessagesAround(ctx context.Context, sessionID string, itemID string, before int, after int) ([]Item, error) {
	var position int64
	err := store.database.QueryRowContext(ctx, `SELECT rowid FROM items WHERE id = ? AND session_id = ?`, itemID, sessionID).Scan(&position)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find item %s: %w", itemID, err)
	}
	earlier, err := store.queryItems(ctx,
		itemSelect+` WHERE session_id = ? AND kind = ? AND rowid <= ? ORDER BY rowid DESC LIMIT ?`,
		sessionID, string(ItemMessage), position, before+1)
	if err != nil {
		return nil, err
	}
	later, err := store.queryItems(ctx,
		itemSelect+` WHERE session_id = ? AND kind = ? AND rowid > ? ORDER BY rowid LIMIT ?`,
		sessionID, string(ItemMessage), position, after)
	if err != nil {
		return nil, err
	}
	around := make([]Item, 0, len(earlier)+len(later))
	for index := len(earlier) - 1; index >= 0; index-- {
		around = append(around, earlier[index])
	}
	return append(around, later...), nil
}

func (store *Store) queryItems(ctx context.Context, query string, arguments ...any) ([]Item, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("query items: %w", err)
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

func (store *Store) ItemsOfKind(ctx context.Context, kind ItemKind) ([]Item, error) {
	return store.queryItems(ctx, itemSelect+` WHERE kind = ? ORDER BY rowid`, string(kind))
}
