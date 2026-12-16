package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Watcher struct {
	ID            string
	BotID         string
	Name          string
	Tool          string
	Arguments     string
	ItemsPath     string
	KeyPath       string
	WatchPaths    string
	Every         time.Duration
	Window        string
	Instruction   string
	Seen          string
	Paused        bool
	PausedReason  string
	Failures      int
	LastError     string
	LastCheckedAt time.Time
	NextCheckAt   time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

const watcherColumns = `id, bot_id, name, tool, arguments, items_path, key_path, watch_paths, every_seconds, window, instruction, seen, paused, paused_reason, failures, last_error, last_checked_at, next_check_at, created_at, updated_at`

func (store *Store) CreateWatcher(ctx context.Context, watcher Watcher) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO watchers (`+watcherColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		watcher.ID, watcher.BotID, watcher.Name, watcher.Tool, watcher.Arguments, watcher.ItemsPath, watcher.KeyPath,
		watcher.WatchPaths, int64(watcher.Every.Seconds()), watcher.Window, watcher.Instruction, watcher.Seen,
		watcher.Paused, watcher.PausedReason, watcher.Failures, watcher.LastError, optionalTime(watcher.LastCheckedAt),
		optionalTime(watcher.NextCheckAt), formatTime(watcher.CreatedAt), formatTime(watcher.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create watcher: %w", err)
	}
	return nil
}

func (store *Store) UpdateWatcher(ctx context.Context, watcher Watcher) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE watchers SET name = ?, tool = ?, arguments = ?, items_path = ?, key_path = ?, watch_paths = ?,
		every_seconds = ?, window = ?, instruction = ?, seen = ?, paused = ?, paused_reason = ?, failures = ?,
		last_error = ?, last_checked_at = ?, next_check_at = ?, updated_at = ? WHERE id = ?`,
		watcher.Name, watcher.Tool, watcher.Arguments, watcher.ItemsPath, watcher.KeyPath, watcher.WatchPaths,
		int64(watcher.Every.Seconds()), watcher.Window, watcher.Instruction, watcher.Seen, watcher.Paused,
		watcher.PausedReason, watcher.Failures, watcher.LastError, optionalTime(watcher.LastCheckedAt),
		optionalTime(watcher.NextCheckAt), formatTime(watcher.UpdatedAt), watcher.ID,
	)
	if err != nil {
		return fmt.Errorf("update watcher %s: %w", watcher.ID, err)
	}
	return requireChange(result)
}

func (store *Store) DeleteWatcher(ctx context.Context, id string) error {
	result, err := store.database.ExecContext(ctx, `DELETE FROM watchers WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete watcher %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) Watcher(ctx context.Context, id string) (Watcher, error) {
	watcher, err := scanWatcher(store.database.QueryRowContext(ctx, `SELECT `+watcherColumns+` FROM watchers WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Watcher{}, ErrNotFound
	}
	return watcher, err
}

func (store *Store) WatchersOfBot(ctx context.Context, botID string) ([]Watcher, error) {
	return store.queryWatchers(ctx, `SELECT `+watcherColumns+` FROM watchers WHERE bot_id = ? ORDER BY created_at`, botID)
}

func (store *Store) ActiveWatchers(ctx context.Context) ([]Watcher, error) {
	return store.queryWatchers(ctx, `SELECT `+watcherColumns+` FROM watchers WHERE paused = 0 AND next_check_at != '' ORDER BY created_at`)
}

func (store *Store) queryWatchers(ctx context.Context, query string, arguments ...any) ([]Watcher, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list watchers: %w", err)
	}
	defer rows.Close()
	watchers := []Watcher{}
	for rows.Next() {
		watcher, err := scanWatcher(rows)
		if err != nil {
			return nil, err
		}
		watchers = append(watchers, watcher)
	}
	return watchers, rows.Err()
}

func scanWatcher(row rowScanner) (Watcher, error) {
	var watcher Watcher
	var everySeconds int64
	var lastCheckedAt, nextCheckAt, createdAt, updatedAt string
	err := row.Scan(&watcher.ID, &watcher.BotID, &watcher.Name, &watcher.Tool, &watcher.Arguments, &watcher.ItemsPath,
		&watcher.KeyPath, &watcher.WatchPaths, &everySeconds, &watcher.Window, &watcher.Instruction, &watcher.Seen,
		&watcher.Paused, &watcher.PausedReason, &watcher.Failures, &watcher.LastError, &lastCheckedAt, &nextCheckAt,
		&createdAt, &updatedAt)
	if err != nil {
		return Watcher{}, err
	}
	watcher.Every = time.Duration(everySeconds) * time.Second
	if lastCheckedAt != "" {
		watcher.LastCheckedAt = parseTime(lastCheckedAt)
	}
	if nextCheckAt != "" {
		watcher.NextCheckAt = parseTime(nextCheckAt)
	}
	watcher.CreatedAt = parseTime(createdAt)
	watcher.UpdatedAt = parseTime(updatedAt)
	return watcher, nil
}

func (store *Store) SaveWatcherCheck(ctx context.Context, watcher Watcher) error {
	_, err := store.database.ExecContext(ctx,
		`UPDATE watchers SET seen = ?, failures = ?, last_error = ?, last_checked_at = ? WHERE id = ?`,
		watcher.Seen, watcher.Failures, watcher.LastError, optionalTime(watcher.LastCheckedAt), watcher.ID,
	)
	if err != nil {
		return fmt.Errorf("save watcher check %s: %w", watcher.ID, err)
	}
	return nil
}

func (store *Store) PauseWatcher(ctx context.Context, id string, reason string) error {
	_, err := store.database.ExecContext(ctx, `UPDATE watchers SET paused = 1, paused_reason = ? WHERE id = ?`, reason, id)
	if err != nil {
		return fmt.Errorf("pause watcher %s: %w", id, err)
	}
	return nil
}

func (store *Store) ScheduleWatcher(ctx context.Context, id string, nextCheckAt time.Time) error {
	_, err := store.database.ExecContext(ctx, `UPDATE watchers SET next_check_at = ? WHERE id = ?`, optionalTime(nextCheckAt), id)
	if err != nil {
		return fmt.Errorf("schedule watcher %s: %w", id, err)
	}
	return nil
}
