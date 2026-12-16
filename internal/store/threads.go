package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type ThreadState string

const (
	ThreadOpen     ThreadState = "open"
	ThreadReady    ThreadState = "ready"
	ThreadFinished ThreadState = "finished"
	ThreadCleaned  ThreadState = "cleaned"
)

type Thread struct {
	ID            string
	BotID         string
	SessionID     string
	Title         string
	State         ThreadState
	Summary       string
	StartedBy     string
	ReportedState ThreadState
	CreatedAt     time.Time
	UpdatedAt     time.Time
	ReadyAt       time.Time
	FinishedAt    time.Time
	NudgedAt      time.Time
}

const threadColumns = `id, bot_id, session_id, title, state, summary, started_by, reported_state, created_at, updated_at, ready_at, finished_at, nudged_at`

func (store *Store) CreateThread(ctx context.Context, thread Thread) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO threads (`+threadColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		thread.ID, thread.BotID, thread.SessionID, thread.Title, string(thread.State), thread.Summary, thread.StartedBy,
		string(thread.ReportedState), formatTime(thread.CreatedAt), formatTime(thread.UpdatedAt),
		optionalTime(thread.ReadyAt), optionalTime(thread.FinishedAt), optionalTime(thread.NudgedAt),
	)
	if err != nil {
		return fmt.Errorf("create thread: %w", err)
	}
	return nil
}

func (store *Store) UpdateThread(ctx context.Context, thread Thread) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE threads SET title = ?, state = ?, summary = ?, reported_state = ?, updated_at = ?, ready_at = ?, finished_at = ?, nudged_at = ? WHERE id = ?`,
		thread.Title, string(thread.State), thread.Summary, string(thread.ReportedState), formatTime(thread.UpdatedAt),
		optionalTime(thread.ReadyAt), optionalTime(thread.FinishedAt), optionalTime(thread.NudgedAt), thread.ID,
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

func (store *Store) ThreadsOfBot(ctx context.Context, botID string) ([]Thread, error) {
	return store.queryThreads(ctx, `SELECT `+threadColumns+` FROM threads WHERE bot_id = ? ORDER BY created_at DESC`, botID)
}

func (store *Store) ThreadsInState(ctx context.Context, state ThreadState) ([]Thread, error) {
	return store.queryThreads(ctx, `SELECT `+threadColumns+` FROM threads WHERE state = ? ORDER BY created_at`, string(state))
}

func (store *Store) UnreportedThreads(ctx context.Context, botID string) ([]Thread, error) {
	return store.queryThreads(ctx,
		`SELECT `+threadColumns+` FROM threads WHERE bot_id = ? AND state != reported_state ORDER BY updated_at`, botID)
}

func (store *Store) MarkThreadReported(ctx context.Context, id string, state ThreadState) error {
	_, err := store.database.ExecContext(ctx, `UPDATE threads SET reported_state = ? WHERE id = ?`, string(state), id)
	if err != nil {
		return fmt.Errorf("mark thread %s reported: %w", id, err)
	}
	return nil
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
	var state, reported, createdAt, updatedAt, readyAt, finishedAt, nudgedAt string
	err := row.Scan(&thread.ID, &thread.BotID, &thread.SessionID, &thread.Title, &state, &thread.Summary, &thread.StartedBy,
		&reported, &createdAt, &updatedAt, &readyAt, &finishedAt, &nudgedAt)
	if err != nil {
		return Thread{}, err
	}
	thread.State = ThreadState(state)
	thread.ReportedState = ThreadState(reported)
	thread.CreatedAt = parseTime(createdAt)
	thread.UpdatedAt = parseTime(updatedAt)
	thread.ReadyAt = parseTime(readyAt)
	thread.FinishedAt = parseTime(finishedAt)
	thread.NudgedAt = parseTime(nudgedAt)
	return thread, nil
}
