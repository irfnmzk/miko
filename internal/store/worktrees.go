package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Worktree struct {
	BotID     string
	Owner     string
	Repo      string
	Source    string
	Branch    string
	Base      string
	Path      string
	CreatedAt time.Time
}

const worktreeColumns = `bot_id, owner, repo, source, branch, base, path, created_at`

func (store *Store) CreateWorktree(ctx context.Context, worktree Worktree) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO worktrees (`+worktreeColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		worktree.BotID, worktree.Owner, worktree.Repo, worktree.Source, worktree.Branch, worktree.Base, worktree.Path,
		formatTime(worktree.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("create worktree %s/%s: %w", worktree.Owner, worktree.Repo, err)
	}
	return nil
}

func (store *Store) Worktree(ctx context.Context, botID string, owner string, repo string) (Worktree, error) {
	row := store.database.QueryRowContext(ctx,
		`SELECT `+worktreeColumns+` FROM worktrees WHERE bot_id = ? AND owner = ? AND repo = ?`, botID, owner, repo)
	worktree, err := scanWorktree(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Worktree{}, ErrNotFound
	}
	if err != nil {
		return Worktree{}, fmt.Errorf("read worktree %s/%s: %w", owner, repo, err)
	}
	return worktree, nil
}

func (store *Store) WorktreesOf(ctx context.Context, botID string, owner string) ([]Worktree, error) {
	rows, err := store.database.QueryContext(ctx,
		`SELECT `+worktreeColumns+` FROM worktrees WHERE bot_id = ? AND owner = ? ORDER BY created_at, repo`, botID, owner)
	if err != nil {
		return nil, fmt.Errorf("list worktrees of %s: %w", owner, err)
	}
	defer rows.Close()
	worktrees := []Worktree{}
	for rows.Next() {
		worktree, err := scanWorktree(rows)
		if err != nil {
			return nil, fmt.Errorf("read worktree row: %w", err)
		}
		worktrees = append(worktrees, worktree)
	}
	return worktrees, rows.Err()
}

func (store *Store) DeleteWorktree(ctx context.Context, botID string, owner string, repo string) error {
	_, err := store.database.ExecContext(ctx,
		`DELETE FROM worktrees WHERE bot_id = ? AND owner = ? AND repo = ?`, botID, owner, repo)
	if err != nil {
		return fmt.Errorf("delete worktree %s/%s: %w", owner, repo, err)
	}
	return nil
}

func scanWorktree(row interface{ Scan(...any) error }) (Worktree, error) {
	var worktree Worktree
	var createdAt string
	err := row.Scan(&worktree.BotID, &worktree.Owner, &worktree.Repo, &worktree.Source, &worktree.Branch, &worktree.Base, &worktree.Path, &createdAt)
	if err != nil {
		return Worktree{}, err
	}
	worktree.CreatedAt = parseTime(createdAt)
	return worktree, nil
}
