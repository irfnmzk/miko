package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type ItemKind string

const (
	ItemMessage    ItemKind = "message"
	ItemThought    ItemKind = "thought"
	ItemToolCall   ItemKind = "tool_call"
	ItemPlan       ItemKind = "plan"
	ItemNotice     ItemKind = "notice"
	ItemError      ItemKind = "error"
	ItemTakeover   ItemKind = "takeover"
	ItemHandoff    ItemKind = "handoff"
	ItemBotMessage ItemKind = "bot_message"
	ItemApproval   ItemKind = "approval"
	ItemQuestion   ItemKind = "question"
	ItemConnection ItemKind = "connection"
	ItemSignIn     ItemKind = "sign_in"
	ItemComputer   ItemKind = "computer"
	ItemSecret     ItemKind = "secret"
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

type ItemPage struct {
	Items    []Item
	HasOlder bool
	HasNewer bool
}

type itemRow struct {
	Item
	rowID int64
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
		`UPDATE items SET kind = ?, role = ?, text = ?, payload = ?, updated_at = ? WHERE id = ?`,
		string(item.Kind), string(item.Role), item.Text, item.Payload, formatTime(item.UpdatedAt), item.ID,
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
	rows, err := store.itemRows(ctx,
		`SELECT rowid, id, session_id, kind, role, text, payload, created_at, updated_at FROM items WHERE session_id = ? ORDER BY rowid`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list items of session %s: %w", sessionID, err)
	}
	return itemsOf(rows), nil
}

func (store *Store) ItemPage(ctx context.Context, sessionID string, beforeID string, afterID string, aroundID string, limit int) (ItemPage, error) {
	if aroundID != "" {
		return store.itemsAround(ctx, sessionID, aroundID, limit)
	}
	if afterID != "" {
		return store.itemsAfter(ctx, sessionID, afterID, limit)
	}
	return store.itemsBefore(ctx, sessionID, beforeID, limit)
}

func (store *Store) itemsBefore(ctx context.Context, sessionID string, beforeID string, limit int) (ItemPage, error) {
	beforeRowID, err := store.itemRowID(ctx, sessionID, beforeID)
	if err != nil {
		return ItemPage{}, err
	}
	query := `SELECT rowid, id, session_id, kind, role, text, payload, created_at, updated_at FROM items WHERE session_id = ?`
	arguments := []any{sessionID}
	if beforeID != "" {
		query += ` AND rowid < ?`
		arguments = append(arguments, beforeRowID)
	}
	query += ` ORDER BY rowid DESC LIMIT ?`
	arguments = append(arguments, limit)
	rows, err := store.itemRows(ctx, query, arguments...)
	if err != nil {
		return ItemPage{}, fmt.Errorf("list items of session %s: %w", sessionID, err)
	}
	reverseItemRows(rows)
	return store.itemPage(ctx, sessionID, rows)
}

func (store *Store) itemsAfter(ctx context.Context, sessionID string, afterID string, limit int) (ItemPage, error) {
	afterRowID, err := store.itemRowID(ctx, sessionID, afterID)
	if err != nil {
		return ItemPage{}, err
	}
	rows, err := store.itemRows(ctx,
		`SELECT rowid, id, session_id, kind, role, text, payload, created_at, updated_at FROM items WHERE session_id = ? AND rowid > ? ORDER BY rowid LIMIT ?`,
		sessionID, afterRowID, limit,
	)
	if err != nil {
		return ItemPage{}, fmt.Errorf("list newer items of session %s: %w", sessionID, err)
	}
	return store.itemPage(ctx, sessionID, rows)
}

func (store *Store) itemsAround(ctx context.Context, sessionID string, itemID string, limit int) (ItemPage, error) {
	rowID, err := store.itemRowID(ctx, sessionID, itemID)
	if err != nil {
		return ItemPage{}, err
	}
	olderLimit := limit / 2
	older, err := store.itemRows(ctx,
		`SELECT rowid, id, session_id, kind, role, text, payload, created_at, updated_at FROM items WHERE session_id = ? AND rowid < ? ORDER BY rowid DESC LIMIT ?`,
		sessionID, rowID, olderLimit,
	)
	if err != nil {
		return ItemPage{}, fmt.Errorf("list older items of session %s: %w", sessionID, err)
	}
	reverseItemRows(older)
	target, err := store.itemRows(ctx,
		`SELECT rowid, id, session_id, kind, role, text, payload, created_at, updated_at FROM items WHERE session_id = ? AND rowid = ?`,
		sessionID, rowID,
	)
	if err != nil {
		return ItemPage{}, fmt.Errorf("read focused item %s: %w", itemID, err)
	}
	newer, err := store.itemRows(ctx,
		`SELECT rowid, id, session_id, kind, role, text, payload, created_at, updated_at FROM items WHERE session_id = ? AND rowid > ? ORDER BY rowid LIMIT ?`,
		sessionID, rowID, limit-olderLimit-1,
	)
	if err != nil {
		return ItemPage{}, fmt.Errorf("list newer items of session %s: %w", sessionID, err)
	}
	return store.itemPage(ctx, sessionID, append(append(older, target...), newer...))
}

func (store *Store) itemRowID(ctx context.Context, sessionID string, itemID string) (int64, error) {
	if itemID == "" {
		return 0, nil
	}
	var rowID int64
	err := store.database.QueryRowContext(ctx,
		`SELECT rowid FROM items WHERE session_id = ? AND id = ?`, sessionID, itemID,
	).Scan(&rowID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("find item %s: %w", itemID, err)
	}
	return rowID, nil
}

func (store *Store) itemPage(ctx context.Context, sessionID string, rows []itemRow) (ItemPage, error) {
	page := ItemPage{Items: itemsOf(rows)}
	if len(rows) == 0 {
		return page, nil
	}
	if err := store.database.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM items WHERE session_id = ? AND rowid < ?)`, sessionID, rows[0].rowID,
	).Scan(&page.HasOlder); err != nil {
		return ItemPage{}, fmt.Errorf("check older items of session %s: %w", sessionID, err)
	}
	if err := store.database.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM items WHERE session_id = ? AND rowid > ?)`, sessionID, rows[len(rows)-1].rowID,
	).Scan(&page.HasNewer); err != nil {
		return ItemPage{}, fmt.Errorf("check newer items of session %s: %w", sessionID, err)
	}
	return page, nil
}

func (store *Store) itemRows(ctx context.Context, query string, arguments ...any) ([]itemRow, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []itemRow{}
	for rows.Next() {
		var item itemRow
		var kind, role, createdAt, updatedAt string
		if err := rows.Scan(&item.rowID, &item.ID, &item.SessionID, &kind, &role, &item.Text, &item.Payload, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("read item row: %w", err)
		}
		item.Kind = ItemKind(kind)
		item.Role = Role(role)
		item.CreatedAt = parseTime(createdAt)
		item.UpdatedAt = parseTime(updatedAt)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func itemsOf(rows []itemRow) []Item {
	items := make([]Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.Item)
	}
	return items
}

func reverseItemRows(rows []itemRow) {
	for left, right := 0, len(rows)-1; left < right; left, right = left+1, right-1 {
		rows[left], rows[right] = rows[right], rows[left]
	}
}

func (store *Store) Item(ctx context.Context, id string) (Item, error) {
	var item Item
	var kind, role, createdAt, updatedAt string
	err := store.database.QueryRowContext(ctx,
		`SELECT id, session_id, kind, role, text, payload, created_at, updated_at FROM items WHERE id = ?`, id,
	).Scan(&item.ID, &item.SessionID, &kind, &role, &item.Text, &item.Payload, &createdAt, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Item{}, ErrNotFound
	}
	if err != nil {
		return Item{}, fmt.Errorf("read item %s: %w", id, err)
	}
	item.Kind = ItemKind(kind)
	item.Role = Role(role)
	item.CreatedAt = parseTime(createdAt)
	item.UpdatedAt = parseTime(updatedAt)
	return item, nil
}

func (store *Store) LastReplyAt(ctx context.Context, sessionID string) (time.Time, error) {
	var last sql.NullString
	err := store.database.QueryRowContext(ctx,
		`SELECT MAX(updated_at) FROM items WHERE session_id = ? AND kind = 'message' AND role = 'assistant' AND text != ''`,
		sessionID).Scan(&last)
	if err != nil {
		return time.Time{}, fmt.Errorf("read last reply of session %s: %w", sessionID, err)
	}
	return parseTime(last.String), nil
}
