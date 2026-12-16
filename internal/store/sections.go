package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Section struct {
	ID        string
	OwnerID   string
	Name      string
	CreatedAt time.Time
}

func (store *Store) CreateSection(ctx context.Context, section Section) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO sections (id, owner_id, name, created_at) VALUES (?, ?, ?, ?)`,
		section.ID, section.OwnerID, section.Name, formatTime(section.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("create section: %w", err)
	}
	return nil
}

func (store *Store) Section(ctx context.Context, id string) (Section, error) {
	var section Section
	var createdAt string
	err := store.database.QueryRowContext(ctx, `SELECT id, owner_id, name, created_at FROM sections WHERE id = ?`, id).Scan(&section.ID, &section.OwnerID, &section.Name, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Section{}, ErrNotFound
	}
	if err != nil {
		return Section{}, fmt.Errorf("read section %s: %w", id, err)
	}
	section.CreatedAt = parseTime(createdAt)
	return section, nil
}

func (store *Store) Sections(ctx context.Context, ownerID string) ([]Section, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT id, owner_id, name, created_at FROM sections WHERE owner_id = ? ORDER BY created_at, id`, ownerID)
	if err != nil {
		return nil, fmt.Errorf("list sections: %w", err)
	}
	defer rows.Close()
	sections := []Section{}
	for rows.Next() {
		var section Section
		var createdAt string
		if err := rows.Scan(&section.ID, &section.OwnerID, &section.Name, &createdAt); err != nil {
			return nil, fmt.Errorf("read section row: %w", err)
		}
		section.CreatedAt = parseTime(createdAt)
		sections = append(sections, section)
	}
	return sections, rows.Err()
}

func (store *Store) RenameSection(ctx context.Context, id string, name string) error {
	result, err := store.database.ExecContext(ctx, `UPDATE sections SET name = ? WHERE id = ?`, name, id)
	if err != nil {
		return fmt.Errorf("rename section %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) DeleteSection(ctx context.Context, id string) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete section: %w", err)
	}
	defer transaction.Rollback()
	result, err := transaction.ExecContext(ctx, `DELETE FROM sections WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete section %s: %w", id, err)
	}
	if err := requireChange(result); err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, `UPDATE bots SET section_id = '' WHERE section_id = ?`, id); err != nil {
		return fmt.Errorf("move bots out of section: %w", err)
	}
	if _, err := transaction.ExecContext(ctx, `UPDATE group_people SET section_id = '' WHERE section_id = ?`, id); err != nil {
		return fmt.Errorf("move groups out of section: %w", err)
	}
	return transaction.Commit()
}
