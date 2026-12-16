package store

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const RunPaused RunStatus = "paused"

type WatcherRun struct {
	ID          string
	WatcherID   string
	BotID       string
	WatcherName string
	SessionID   string
	Events      int
	Status      RunStatus
	Result      string
	Delivered   bool
	StartedAt   time.Time
	FinishedAt  time.Time
}

const watcherRunColumns = `id, watcher_id, bot_id, watcher_name, session_id, events, status, result, delivered, started_at, finished_at`

func (store *Store) CreateWatcherRun(ctx context.Context, run WatcherRun) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO watcher_runs (`+watcherRunColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		run.ID, run.WatcherID, run.BotID, run.WatcherName, run.SessionID, run.Events, string(run.Status), run.Result,
		run.Delivered, formatTime(run.StartedAt), optionalTime(run.FinishedAt),
	)
	if err != nil {
		return fmt.Errorf("create watcher run: %w", err)
	}
	return nil
}

func (store *Store) FinishWatcherRun(ctx context.Context, id string, status RunStatus, result string, finishedAt time.Time) error {
	_, err := store.database.ExecContext(ctx,
		`UPDATE watcher_runs SET status = ?, result = ?, finished_at = ? WHERE id = ?`,
		string(status), result, formatTime(finishedAt), id,
	)
	if err != nil {
		return fmt.Errorf("finish watcher run %s: %w", id, err)
	}
	return nil
}

func (store *Store) FailRunningWatcherRuns(ctx context.Context, result string, finishedAt time.Time) error {
	_, err := store.database.ExecContext(ctx,
		`UPDATE watcher_runs SET status = ?, result = ?, finished_at = ? WHERE status = ?`,
		string(RunFailed), result, formatTime(finishedAt), string(RunRunning),
	)
	if err != nil {
		return fmt.Errorf("fail running watcher runs: %w", err)
	}
	return nil
}

func (store *Store) RecentWatcherRuns(ctx context.Context, watcherID string, limit int) ([]WatcherRun, error) {
	return store.queryWatcherRuns(ctx,
		`SELECT `+watcherRunColumns+` FROM watcher_runs WHERE watcher_id = ? AND status != ? ORDER BY rowid DESC LIMIT ?`,
		watcherID, string(RunRunning), limit)
}

func (store *Store) CountWatcherWakesSince(ctx context.Context, watcherID string, since time.Time) (int, error) {
	var count int
	err := store.database.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM watcher_runs WHERE watcher_id = ? AND status != ? AND started_at >= ?`,
		watcherID, string(RunPaused), formatTime(since),
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count watcher wakes: %w", err)
	}
	return count, nil
}

func (store *Store) UndeliveredWatcherRuns(ctx context.Context, botID string) ([]WatcherRun, error) {
	return store.queryWatcherRuns(ctx,
		`SELECT `+watcherRunColumns+` FROM watcher_runs WHERE bot_id = ? AND delivered = 0 AND status != ? ORDER BY rowid`,
		botID, string(RunRunning))
}

func (store *Store) MarkWatcherRunsDelivered(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(ids)), ", ")
	arguments := make([]any, 0, len(ids))
	for _, id := range ids {
		arguments = append(arguments, id)
	}
	_, err := store.database.ExecContext(ctx, `UPDATE watcher_runs SET delivered = 1 WHERE id IN (`+placeholders+`)`, arguments...)
	if err != nil {
		return fmt.Errorf("mark watcher runs delivered: %w", err)
	}
	return nil
}

func (store *Store) queryWatcherRuns(ctx context.Context, query string, arguments ...any) ([]WatcherRun, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list watcher runs: %w", err)
	}
	defer rows.Close()
	runs := []WatcherRun{}
	for rows.Next() {
		run, err := scanWatcherRun(rows)
		if err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func scanWatcherRun(row rowScanner) (WatcherRun, error) {
	var run WatcherRun
	var status, startedAt, finishedAt string
	err := row.Scan(&run.ID, &run.WatcherID, &run.BotID, &run.WatcherName, &run.SessionID, &run.Events, &status,
		&run.Result, &run.Delivered, &startedAt, &finishedAt)
	if err != nil {
		return WatcherRun{}, err
	}
	run.Status = RunStatus(status)
	run.StartedAt = parseTime(startedAt)
	if finishedAt != "" {
		run.FinishedAt = parseTime(finishedAt)
	}
	return run, nil
}
