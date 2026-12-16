package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type ComputerRequestState string

const (
	ComputerRequestPending  ComputerRequestState = "pending"
	ComputerRequestWorking  ComputerRequestState = "working"
	ComputerRequestDone     ComputerRequestState = "done"
	ComputerRequestFailed   ComputerRequestState = "failed"
	ComputerRequestRejected ComputerRequestState = "rejected"
	ComputerRequestReplaced ComputerRequestState = "replaced"
)

type ComputerRequest struct {
	ID         string
	BotID      string
	ItemID     string
	Action     string
	Name       string
	MachineID  string
	ComputerID string
	CPUs       float64
	MemoryMB   int
	State      ComputerRequestState
	Error      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

const computerRequestColumns = `id, bot_id, item_id, action, name, machine_id, computer_id, cpus, memory_mb, state, error, created_at, updated_at`

func (store *Store) CreateComputerRequest(ctx context.Context, request ComputerRequest) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO computer_requests (`+computerRequestColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		request.ID, request.BotID, request.ItemID, request.Action, request.Name, request.MachineID, request.ComputerID,
		request.CPUs, request.MemoryMB, string(request.State), request.Error, formatTime(request.CreatedAt), formatTime(request.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create computer request: %w", err)
	}
	return nil
}

func (store *Store) UpdateComputerRequest(ctx context.Context, request ComputerRequest) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE computer_requests SET item_id = ?, state = ?, error = ?, computer_id = ?, updated_at = ? WHERE id = ?`,
		request.ItemID, string(request.State), request.Error, request.ComputerID, formatTime(request.UpdatedAt), request.ID,
	)
	if err != nil {
		return fmt.Errorf("update computer request %s: %w", request.ID, err)
	}
	return requireChange(result)
}

func (store *Store) ComputerRequest(ctx context.Context, id string) (ComputerRequest, error) {
	request, err := scanComputerRequest(store.database.QueryRowContext(ctx, `SELECT `+computerRequestColumns+` FROM computer_requests WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ComputerRequest{}, ErrNotFound
	}
	if err != nil {
		return ComputerRequest{}, fmt.Errorf("read computer request %s: %w", id, err)
	}
	return request, nil
}

func (store *Store) ComputerRequestOfItem(ctx context.Context, itemID string) (ComputerRequest, error) {
	request, err := scanComputerRequest(store.database.QueryRowContext(ctx, `SELECT `+computerRequestColumns+` FROM computer_requests WHERE item_id = ?`, itemID))
	if errors.Is(err, sql.ErrNoRows) {
		return ComputerRequest{}, ErrNotFound
	}
	if err != nil {
		return ComputerRequest{}, fmt.Errorf("read computer request of item %s: %w", itemID, err)
	}
	return request, nil
}

func (store *Store) OpenComputerRequests(ctx context.Context, botID string) ([]ComputerRequest, error) {
	rows, err := store.database.QueryContext(ctx,
		`SELECT `+computerRequestColumns+` FROM computer_requests WHERE bot_id = ? AND state IN ('pending', 'working') ORDER BY created_at`, botID)
	if err != nil {
		return nil, fmt.Errorf("list open computer requests: %w", err)
	}
	defer rows.Close()
	requests := []ComputerRequest{}
	for rows.Next() {
		request, err := scanComputerRequest(rows)
		if err != nil {
			return nil, fmt.Errorf("read computer request row: %w", err)
		}
		requests = append(requests, request)
	}
	return requests, rows.Err()
}

func (store *Store) FailWorkingComputerRequests(ctx context.Context, message string, now time.Time) ([]ComputerRequest, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT `+computerRequestColumns+` FROM computer_requests WHERE state = 'working'`)
	if err != nil {
		return nil, fmt.Errorf("list working computer requests: %w", err)
	}
	working := []ComputerRequest{}
	for rows.Next() {
		request, err := scanComputerRequest(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("read computer request row: %w", err)
		}
		working = append(working, request)
	}
	rows.Close()
	for index := range working {
		working[index].State = ComputerRequestFailed
		working[index].Error = message
		working[index].UpdatedAt = now
		if err := store.UpdateComputerRequest(ctx, working[index]); err != nil {
			return nil, err
		}
	}
	return working, nil
}

func scanComputerRequest(row rowScanner) (ComputerRequest, error) {
	var request ComputerRequest
	var state, createdAt, updatedAt string
	err := row.Scan(&request.ID, &request.BotID, &request.ItemID, &request.Action, &request.Name, &request.MachineID, &request.ComputerID,
		&request.CPUs, &request.MemoryMB, &state, &request.Error, &createdAt, &updatedAt)
	if err != nil {
		return ComputerRequest{}, err
	}
	request.State = ComputerRequestState(state)
	request.CreatedAt = parseTime(createdAt)
	request.UpdatedAt = parseTime(updatedAt)
	return request, nil
}
