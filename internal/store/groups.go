package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Group struct {
	ID        string
	Name      string
	SessionID string
	SectionID string
	Pinned    bool
	BotIDs    []string
	CreatedAt time.Time
	UpdatedAt time.Time
}

const groupColumns = `id, name, session_id, section_id, pinned, created_at, updated_at`

func (store *Store) CreateGroup(ctx context.Context, group Group) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO groups (`+groupColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		group.ID, group.Name, group.SessionID, group.SectionID, group.Pinned, formatTime(group.CreatedAt), formatTime(group.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create group: %w", err)
	}
	return store.SetGroupMembers(ctx, group.ID, group.BotIDs)
}

func (store *Store) Group(ctx context.Context, id string) (Group, error) {
	group, err := scanGroup(store.database.QueryRowContext(ctx, `SELECT `+groupColumns+` FROM groups WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Group{}, ErrNotFound
	}
	if err != nil {
		return Group{}, fmt.Errorf("read group %s: %w", id, err)
	}
	return store.withMembers(ctx, group)
}

func (store *Store) GroupOfSession(ctx context.Context, sessionID string) (Group, error) {
	group, err := scanGroup(store.database.QueryRowContext(ctx, `SELECT `+groupColumns+` FROM groups WHERE session_id = ?`, sessionID))
	if errors.Is(err, sql.ErrNoRows) {
		return Group{}, ErrNotFound
	}
	if err != nil {
		return Group{}, fmt.Errorf("read group of session %s: %w", sessionID, err)
	}
	return store.withMembers(ctx, group)
}

func (store *Store) Groups(ctx context.Context) ([]Group, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT `+groupColumns+` FROM groups ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list groups: %w", err)
	}
	groups := []Group{}
	for rows.Next() {
		group, err := scanGroup(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("read group row: %w", err)
		}
		groups = append(groups, group)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for index := range groups {
		if groups[index], err = store.withMembers(ctx, groups[index]); err != nil {
			return nil, err
		}
	}
	return groups, nil
}

func (store *Store) GroupsOfBot(ctx context.Context, botID string) ([]Group, error) {
	groups, err := store.Groups(ctx)
	if err != nil {
		return nil, err
	}
	joined := []Group{}
	for _, group := range groups {
		if group.HasMember(botID) {
			joined = append(joined, group)
		}
	}
	return joined, nil
}

func (group Group) HasMember(botID string) bool {
	for _, member := range group.BotIDs {
		if member == botID {
			return true
		}
	}
	return false
}

func (store *Store) RenameGroup(ctx context.Context, id string, name string, updatedAt time.Time) error {
	result, err := store.database.ExecContext(ctx, `UPDATE groups SET name = ?, updated_at = ? WHERE id = ?`, name, formatTime(updatedAt), id)
	if err != nil {
		return fmt.Errorf("rename group %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) PlaceGroup(ctx context.Context, id string, sectionID string, pinned bool, updatedAt time.Time) error {
	result, err := store.database.ExecContext(ctx, `UPDATE groups SET section_id = ?, pinned = ?, updated_at = ? WHERE id = ?`, sectionID, pinned, formatTime(updatedAt), id)
	if err != nil {
		return fmt.Errorf("place group %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) SetGroupMembers(ctx context.Context, groupID string, botIDs []string) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin group members: %w", err)
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(ctx, `DELETE FROM group_members WHERE group_id = ?`, groupID); err != nil {
		return fmt.Errorf("clear group members: %w", err)
	}
	for position, botID := range botIDs {
		if _, err := transaction.ExecContext(ctx, `INSERT INTO group_members (group_id, bot_id, position) VALUES (?, ?, ?)`, groupID, botID, position); err != nil {
			return fmt.Errorf("add group member: %w", err)
		}
	}
	if _, err := transaction.ExecContext(ctx, `DELETE FROM group_cursors WHERE group_id = ? AND bot_id NOT IN (SELECT bot_id FROM group_members WHERE group_id = ?)`, groupID, groupID); err != nil {
		return fmt.Errorf("drop cursors of removed members: %w", err)
	}
	return transaction.Commit()
}

func (store *Store) DeleteGroup(ctx context.Context, id string) error {
	group, err := store.Group(ctx, id)
	if err != nil {
		return err
	}
	if _, err := store.database.ExecContext(ctx, `DELETE FROM groups WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete group %s: %w", id, err)
	}
	if _, err := store.database.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, group.SessionID); err != nil {
		return fmt.Errorf("delete group chat %s: %w", id, err)
	}
	return nil
}

func (store *Store) GroupCursor(ctx context.Context, groupID string, botID string) (string, error) {
	var itemID string
	err := store.database.QueryRowContext(ctx, `SELECT last_item_id FROM group_cursors WHERE group_id = ? AND bot_id = ?`, groupID, botID).Scan(&itemID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read group cursor: %w", err)
	}
	return itemID, nil
}

func (store *Store) SetGroupCursor(ctx context.Context, groupID string, botID string, itemID string) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO group_cursors (group_id, bot_id, last_item_id) VALUES (?, ?, ?)
		 ON CONFLICT (group_id, bot_id) DO UPDATE SET last_item_id = excluded.last_item_id`,
		groupID, botID, itemID,
	)
	if err != nil {
		return fmt.Errorf("save group cursor: %w", err)
	}
	return nil
}

func (store *Store) ResetGroupCursors(ctx context.Context, botID string) error {
	if _, err := store.database.ExecContext(ctx, `DELETE FROM group_cursors WHERE bot_id = ?`, botID); err != nil {
		return fmt.Errorf("reset group cursors: %w", err)
	}
	return nil
}

func (store *Store) withMembers(ctx context.Context, group Group) (Group, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT bot_id FROM group_members WHERE group_id = ? ORDER BY position`, group.ID)
	if err != nil {
		return Group{}, fmt.Errorf("list group members: %w", err)
	}
	defer rows.Close()
	group.BotIDs = []string{}
	for rows.Next() {
		var botID string
		if err := rows.Scan(&botID); err != nil {
			return Group{}, fmt.Errorf("read group member: %w", err)
		}
		group.BotIDs = append(group.BotIDs, botID)
	}
	return group, rows.Err()
}

func scanGroup(row rowScanner) (Group, error) {
	var group Group
	var createdAt, updatedAt string
	if err := row.Scan(&group.ID, &group.Name, &group.SessionID, &group.SectionID, &group.Pinned, &createdAt, &updatedAt); err != nil {
		return Group{}, err
	}
	group.CreatedAt = parseTime(createdAt)
	group.UpdatedAt = parseTime(updatedAt)
	return group, nil
}
