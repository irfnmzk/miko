package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Thread struct {
	ID        string
	BotID     string
	SessionID string
	TaskID    string
	Title     string
	Summary   string
	StartedBy string
	CreatedAt time.Time
	UpdatedAt time.Time
	CleanedAt time.Time
}

func (thread Thread) Cleaned() bool {
	return !thread.CleanedAt.IsZero()
}

const threadColumns = `id, bot_id, session_id, task_id, title, summary, started_by, created_at, updated_at, cleaned_at`

func (store *Store) CreateThread(ctx context.Context, thread Thread) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO threads (`+threadColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		thread.ID, thread.BotID, thread.SessionID, thread.TaskID, thread.Title, thread.Summary, thread.StartedBy,
		formatTime(thread.CreatedAt), formatTime(thread.UpdatedAt), optionalTime(thread.CleanedAt),
	)
	if err != nil {
		return fmt.Errorf("create thread: %w", err)
	}
	return nil
}

func (store *Store) UpdateThread(ctx context.Context, thread Thread) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE threads SET title = ?, summary = ?, updated_at = ?, cleaned_at = ? WHERE id = ?`,
		thread.Title, thread.Summary, formatTime(thread.UpdatedAt), optionalTime(thread.CleanedAt), thread.ID,
	)
	if err != nil {
		return fmt.Errorf("update thread %s: %w", thread.ID, err)
	}
	return requireChange(result)
}

func (store *Store) Thread(ctx context.Context, id string) (Thread, error) {
	return store.queryThread(ctx, `SELECT `+threadColumns+` FROM threads WHERE id = ?`, id)
}

func (store *Store) ThreadOfSession(ctx context.Context, sessionID string) (Thread, error) {
	return store.queryThread(ctx, `SELECT `+threadColumns+` FROM threads WHERE session_id = ?`, sessionID)
}

func (store *Store) ThreadOfTask(ctx context.Context, taskID string) (Thread, error) {
	return store.queryThread(ctx, `SELECT `+threadColumns+` FROM threads WHERE task_id = ?`, taskID)
}

func (store *Store) ThreadsOfBot(ctx context.Context, botID string) ([]Thread, error) {
	return store.queryThreads(ctx, `SELECT `+threadColumns+` FROM threads WHERE bot_id = ? ORDER BY created_at DESC`, botID)
}

func (store *Store) queryThread(ctx context.Context, query string, argument string) (Thread, error) {
	thread, err := scanThread(store.database.QueryRowContext(ctx, query, argument))
	if errors.Is(err, sql.ErrNoRows) {
		return Thread{}, ErrNotFound
	}
	if err != nil {
		return Thread{}, fmt.Errorf("read thread %s: %w", argument, err)
	}
	return thread, nil
}

func (store *Store) queryThreads(ctx context.Context, query string, arguments ...any) ([]Thread, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list threads: %w", err)
	}
	defer rows.Close()
	threads := []Thread{}
	for rows.Next() {
		thread, err := scanThread(rows)
		if err != nil {
			return nil, fmt.Errorf("read thread row: %w", err)
		}
		threads = append(threads, thread)
	}
	return threads, rows.Err()
}

func scanThread(row interface{ Scan(...any) error }) (Thread, error) {
	var thread Thread
	var createdAt, updatedAt, cleanedAt string
	err := row.Scan(&thread.ID, &thread.BotID, &thread.SessionID, &thread.TaskID, &thread.Title, &thread.Summary, &thread.StartedBy,
		&createdAt, &updatedAt, &cleanedAt)
	if err != nil {
		return Thread{}, err
	}
	thread.CreatedAt = parseTime(createdAt)
	thread.UpdatedAt = parseTime(updatedAt)
	thread.CleanedAt = parseTime(cleanedAt)
	return thread, nil
}
