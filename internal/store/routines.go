package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Routine struct {
	ID           string
	BotID        string
	Name         string
	Instructions string
	Schedule     string
	Paused       bool
	NextRunAt    time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

const routineColumns = `id, bot_id, name, instructions, schedule, paused, next_run_at, created_at, updated_at`

func (store *Store) CreateRoutine(ctx context.Context, routine Routine) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO routines (`+routineColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		routine.ID, routine.BotID, routine.Name, routine.Instructions, routine.Schedule, routine.Paused,
		optionalTime(routine.NextRunAt), formatTime(routine.CreatedAt), formatTime(routine.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create routine: %w", err)
	}
	return nil
}

func (store *Store) UpdateRoutine(ctx context.Context, routine Routine) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE routines SET name = ?, instructions = ?, schedule = ?, paused = ?, next_run_at = ?, updated_at = ? WHERE id = ?`,
		routine.Name, routine.Instructions, routine.Schedule, routine.Paused, optionalTime(routine.NextRunAt),
		formatTime(routine.UpdatedAt), routine.ID,
	)
	if err != nil {
		return fmt.Errorf("update routine %s: %w", routine.ID, err)
	}
	return requireChange(result)
}

func (store *Store) DeleteRoutine(ctx context.Context, id string) error {
	result, err := store.database.ExecContext(ctx, `DELETE FROM routines WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete routine %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) Routine(ctx context.Context, id string) (Routine, error) {
	routine, err := scanRoutine(store.database.QueryRowContext(ctx, `SELECT `+routineColumns+` FROM routines WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Routine{}, ErrNotFound
	}
	return routine, err
}

func (store *Store) RoutinesOfBot(ctx context.Context, botID string) ([]Routine, error) {
	return store.queryRoutines(ctx, `SELECT `+routineColumns+` FROM routines WHERE bot_id = ? ORDER BY created_at`, botID)
}

func (store *Store) ActiveRoutines(ctx context.Context) ([]Routine, error) {
	return store.queryRoutines(ctx, `SELECT `+routineColumns+` FROM routines WHERE paused = 0 AND next_run_at != '' ORDER BY created_at`)
}

func (store *Store) queryRoutines(ctx context.Context, query string, arguments ...any) ([]Routine, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list routines: %w", err)
	}
	defer rows.Close()
	routines := []Routine{}
	for rows.Next() {
		routine, err := scanRoutine(rows)
		if err != nil {
			return nil, err
		}
		routines = append(routines, routine)
	}
	return routines, rows.Err()
}

func scanRoutine(row rowScanner) (Routine, error) {
	var routine Routine
	var nextRunAt, createdAt, updatedAt string
	err := row.Scan(&routine.ID, &routine.BotID, &routine.Name, &routine.Instructions, &routine.Schedule,
		&routine.Paused, &nextRunAt, &createdAt, &updatedAt)
	if err != nil {
		return Routine{}, err
	}
	if nextRunAt != "" {
		routine.NextRunAt = parseTime(nextRunAt)
	}
	routine.CreatedAt = parseTime(createdAt)
	routine.UpdatedAt = parseTime(updatedAt)
	return routine, nil
}
