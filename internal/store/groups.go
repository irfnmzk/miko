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
	OwnerID   string
	Name      string
	SessionID string
	SectionID string
	Pinned    bool
	BotIDs    []string
	PeopleIDs []string
	CreatedAt time.Time
	UpdatedAt time.Time
}

const groupColumns = `id, owner_id, name, session_id, section_id, pinned, created_at, updated_at`

func (store *Store) CreateGroup(ctx context.Context, group Group) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO groups (`+groupColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		group.ID, group.OwnerID, group.Name, group.SessionID, "", false, formatTime(group.CreatedAt), formatTime(group.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create group: %w", err)
	}
	if err := store.SetGroupPeople(ctx, group.ID, group.PeopleIDs); err != nil {
		return err
	}
	if contains(group.PeopleIDs, group.OwnerID) {
		if err := store.PlaceGroup(ctx, group.ID, group.OwnerID, group.SectionID, group.Pinned, group.UpdatedAt); err != nil {
			return err
		}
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
	return store.queryGroups(ctx, `SELECT `+groupColumns+` FROM groups ORDER BY created_at`)
}

func (store *Store) GroupsOf(ctx context.Context, memberID string) ([]Group, error) {
	return store.queryGroups(ctx,
		`SELECT groups.id, groups.owner_id, groups.name, groups.session_id, group_people.section_id, group_people.pinned, groups.created_at, groups.updated_at
		 FROM groups JOIN group_people ON group_people.group_id = groups.id
		 WHERE group_people.member_id = ? ORDER BY groups.created_at`, memberID)
}

func (store *Store) GroupFor(ctx context.Context, id string, memberID string) (Group, error) {
	group, err := scanGroup(store.database.QueryRowContext(ctx,
		`SELECT groups.id, groups.owner_id, groups.name, groups.session_id, group_people.section_id, group_people.pinned, groups.created_at, groups.updated_at
		 FROM groups JOIN group_people ON group_people.group_id = groups.id
		 WHERE groups.id = ? AND group_people.member_id = ?`, id, memberID))
	if errors.Is(err, sql.ErrNoRows) {
		return Group{}, ErrNotFound
	}
	if err != nil {
		return Group{}, fmt.Errorf("read group %s: %w", id, err)
	}
	return store.withMembers(ctx, group)
}

func (store *Store) queryGroups(ctx context.Context, query string, arguments ...any) ([]Group, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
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
	return contains(group.BotIDs, botID)
}

func (group Group) HasPerson(memberID string) bool {
	return contains(group.PeopleIDs, memberID)
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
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

func (store *Store) PlaceGroup(ctx context.Context, id string, memberID string, sectionID string, pinned bool, updatedAt time.Time) error {
	result, err := store.database.ExecContext(ctx, `UPDATE group_people SET section_id = ?, pinned = ? WHERE group_id = ? AND member_id = ?`, sectionID, pinned, id, memberID)
	if err != nil {
		return fmt.Errorf("place group %s: %w", id, err)
	}
	if err := requireChange(result); err != nil {
		return err
	}
	if _, err := store.database.ExecContext(ctx, `UPDATE groups SET updated_at = ? WHERE id = ?`, formatTime(updatedAt), id); err != nil {
		return fmt.Errorf("touch group %s: %w", id, err)
	}
	return nil
}

func (store *Store) SetGroupOwner(ctx context.Context, id string, ownerID string) error {
	result, err := store.database.ExecContext(ctx, `UPDATE groups SET owner_id = ? WHERE id = ?`, ownerID, id)
	if err != nil {
		return fmt.Errorf("hand over group %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) SetGroupPeople(ctx context.Context, groupID string, memberIDs []string) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin group people: %w", err)
	}
	defer transaction.Rollback()
	for _, memberID := range memberIDs {
		if _, err := transaction.ExecContext(ctx, `INSERT INTO group_people (group_id, member_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, groupID, memberID); err != nil {
			return fmt.Errorf("add group person: %w", err)
		}
	}
	rows, err := transaction.QueryContext(ctx, `SELECT member_id FROM group_people WHERE group_id = ?`, groupID)
	if err != nil {
		return fmt.Errorf("list group people: %w", err)
	}
	stale := []string{}
	for rows.Next() {
		var memberID string
		if err := rows.Scan(&memberID); err != nil {
			rows.Close()
			return fmt.Errorf("read group person: %w", err)
		}
		if !contains(memberIDs, memberID) {
			stale = append(stale, memberID)
		}
	}
	rows.Close()
	for _, memberID := range stale {
		if _, err := transaction.ExecContext(ctx, `DELETE FROM group_people WHERE group_id = ? AND member_id = ?`, groupID, memberID); err != nil {
			return fmt.Errorf("remove group person: %w", err)
		}
	}
	return transaction.Commit()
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
	botIDs, err := store.groupColumn(ctx, `SELECT bot_id FROM group_members WHERE group_id = ? ORDER BY position`, group.ID)
	if err != nil {
		return Group{}, fmt.Errorf("list group members: %w", err)
	}
	peopleIDs, err := store.groupColumn(ctx,
		`SELECT group_people.member_id FROM group_people JOIN members ON members.id = group_people.member_id
		 WHERE group_people.group_id = ? ORDER BY members.created_at`, group.ID)
	if err != nil {
		return Group{}, fmt.Errorf("list group people: %w", err)
	}
	group.BotIDs = botIDs
	group.PeopleIDs = peopleIDs
	return group, nil
}

func (store *Store) groupColumn(ctx context.Context, query string, groupID string) ([]string, error) {
	rows, err := store.database.QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := []string{}
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

func scanGroup(row rowScanner) (Group, error) {
	var group Group
	var createdAt, updatedAt string
	if err := row.Scan(&group.ID, &group.OwnerID, &group.Name, &group.SessionID, &group.SectionID, &group.Pinned, &createdAt, &updatedAt); err != nil {
		return Group{}, err
	}
	group.CreatedAt = parseTime(createdAt)
	group.UpdatedAt = parseTime(updatedAt)
	return group, nil
}
