package store

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type RunStatus string

const (
	RunRunning RunStatus = "running"
	RunPosted  RunStatus = "posted"
	RunQuiet   RunStatus = "quiet"
	RunFailed  RunStatus = "failed"
)

type RoutineRun struct {
	ID          string
	RoutineID   string
	BotID       string
	RoutineName string
	SessionID   string
	Status      RunStatus
	Result      string
	LateBy      time.Duration
	Delivered   bool
	StartedAt   time.Time
	FinishedAt  time.Time
}

const runColumns = `id, routine_id, bot_id, routine_name, session_id, status, result, late_seconds, delivered, started_at, finished_at`

func (store *Store) CreateRun(ctx context.Context, run RoutineRun) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO routine_runs (`+runColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		run.ID, run.RoutineID, run.BotID, run.RoutineName, run.SessionID, string(run.Status), run.Result,
		int64(run.LateBy.Seconds()), run.Delivered, formatTime(run.StartedAt), optionalTime(run.FinishedAt),
	)
	if err != nil {
		return fmt.Errorf("create routine run: %w", err)
	}
	return nil
}

func (store *Store) FinishRun(ctx context.Context, id string, status RunStatus, result string, finishedAt time.Time) error {
	_, err := store.database.ExecContext(ctx,
		`UPDATE routine_runs SET status = ?, result = ?, finished_at = ? WHERE id = ?`,
		string(status), result, formatTime(finishedAt), id,
	)
	if err != nil {
		return fmt.Errorf("finish routine run %s: %w", id, err)
	}
	return nil
}

func (store *Store) FailRunningRuns(ctx context.Context, result string, finishedAt time.Time) error {
	_, err := store.database.ExecContext(ctx,
		`UPDATE routine_runs SET status = ?, result = ?, finished_at = ? WHERE status = ?`,
		string(RunFailed), result, formatTime(finishedAt), string(RunRunning),
	)
	if err != nil {
		return fmt.Errorf("fail running routine runs: %w", err)
	}
	return nil
}

func (store *Store) RecentRuns(ctx context.Context, routineID string, limit int) ([]RoutineRun, error) {
	return store.queryRuns(ctx,
		`SELECT `+runColumns+` FROM routine_runs WHERE routine_id = ? AND status != ? ORDER BY rowid DESC LIMIT ?`,
		routineID, string(RunRunning), limit)
}

func (store *Store) UndeliveredRuns(ctx context.Context, botID string) ([]RoutineRun, error) {
	return store.queryRuns(ctx,
		`SELECT `+runColumns+` FROM routine_runs WHERE bot_id = ? AND delivered = 0 AND status != ? ORDER BY rowid`,
		botID, string(RunRunning))
}

func (store *Store) MarkRunsDelivered(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(ids)), ", ")
	arguments := make([]any, 0, len(ids))
	for _, id := range ids {
		arguments = append(arguments, id)
	}
	_, err := store.database.ExecContext(ctx, `UPDATE routine_runs SET delivered = 1 WHERE id IN (`+placeholders+`)`, arguments...)
	if err != nil {
		return fmt.Errorf("mark routine runs delivered: %w", err)
	}
	return nil
}

func (store *Store) queryRuns(ctx context.Context, query string, arguments ...any) ([]RoutineRun, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list routine runs: %w", err)
	}
	defer rows.Close()
	runs := []RoutineRun{}
	for rows.Next() {
		run, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func scanRun(row rowScanner) (RoutineRun, error) {
	var run RoutineRun
	var status, startedAt, finishedAt string
	var lateSeconds int64
	err := row.Scan(&run.ID, &run.RoutineID, &run.BotID, &run.RoutineName, &run.SessionID, &status, &run.Result,
		&lateSeconds, &run.Delivered, &startedAt, &finishedAt)
	if err != nil {
		return RoutineRun{}, err
	}
	run.Status = RunStatus(status)
	run.LateBy = time.Duration(lateSeconds) * time.Second
	run.StartedAt = parseTime(startedAt)
	if finishedAt != "" {
		run.FinishedAt = parseTime(finishedAt)
	}
	return run, nil
}

func (store *Store) LinkSessionToBot(ctx context.Context, sessionID string, botID string) error {
	if _, err := store.database.ExecContext(ctx, `UPDATE sessions SET bot_id = ? WHERE id = ?`, botID, sessionID); err != nil {
		return fmt.Errorf("link session %s to bot: %w", sessionID, err)
	}
	return nil
}
