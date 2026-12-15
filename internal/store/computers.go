package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const BuiltInComputerID = "built-in"

type Computer struct {
	ID        string
	Name      string
	Kind      string
	Host      string
	Port      int
	Username  string
	HostKey   string
	Runtime   string
	TokenHash string
	CreatedAt time.Time
	UpdatedAt time.Time
}

const computerColumns = `id, name, kind, host, port, username, host_key, runtime, token_hash, created_at, updated_at`

func (store *Store) Computers(ctx context.Context) ([]Computer, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT `+computerColumns+` FROM computers ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list computers: %w", err)
	}
	defer rows.Close()
	computers := []Computer{}
	for rows.Next() {
		computer, err := scanComputer(rows)
		if err != nil {
			return nil, fmt.Errorf("read computer row: %w", err)
		}
		computers = append(computers, computer)
	}
	return computers, rows.Err()
}

func (store *Store) Computer(ctx context.Context, id string) (Computer, error) {
	computer, err := scanComputer(store.database.QueryRowContext(ctx, `SELECT `+computerColumns+` FROM computers WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Computer{}, ErrNotFound
	}
	if err != nil {
		return Computer{}, fmt.Errorf("read computer %s: %w", id, err)
	}
	return computer, nil
}

func (store *Store) ComputerByToken(ctx context.Context, tokenHash string) (Computer, error) {
	if tokenHash == "" {
		return Computer{}, ErrNotFound
	}
	computer, err := scanComputer(store.database.QueryRowContext(ctx, `SELECT `+computerColumns+` FROM computers WHERE token_hash = ?`, tokenHash))
	if errors.Is(err, sql.ErrNoRows) {
		return Computer{}, ErrNotFound
	}
	if err != nil {
		return Computer{}, fmt.Errorf("read computer by token: %w", err)
	}
	return computer, nil
}

func (store *Store) CreateComputer(ctx context.Context, computer Computer) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO computers (`+computerColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		computer.ID, computer.Name, computer.Kind, computer.Host, computer.Port, computer.Username, computer.HostKey, computer.Runtime, computer.TokenHash,
		formatTime(computer.CreatedAt), formatTime(computer.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create computer: %w", err)
	}
	return nil
}

func (store *Store) DeleteComputer(ctx context.Context, id string) error {
	result, err := store.database.ExecContext(ctx, `DELETE FROM computers WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete computer %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) BotComputer(ctx context.Context, botID string) (string, error) {
	var computerID string
	err := store.database.QueryRowContext(ctx, `SELECT computer_id FROM bots WHERE id = ?`, botID).Scan(&computerID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("read computer of bot %s: %w", botID, err)
	}
	return computerID, nil
}

func (store *Store) SetBotComputer(ctx context.Context, botID string, computerID string) error {
	result, err := store.database.ExecContext(ctx, `UPDATE bots SET computer_id = ? WHERE id = ?`, computerID, botID)
	if err != nil {
		return fmt.Errorf("move bot %s: %w", botID, err)
	}
	return requireChange(result)
}

func (store *Store) BotsOnComputer(ctx context.Context, computerID string) ([]string, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT id FROM bots WHERE computer_id = ? AND archived_at = '' ORDER BY created_at`, computerID)
	if err != nil {
		return nil, fmt.Errorf("list bots on computer %s: %w", computerID, err)
	}
	defer rows.Close()
	botIDs := []string{}
	for rows.Next() {
		var botID string
		if err := rows.Scan(&botID); err != nil {
			return nil, fmt.Errorf("read bot id: %w", err)
		}
		botIDs = append(botIDs, botID)
	}
	return botIDs, rows.Err()
}

func (store *Store) SessionByHarnessSessionID(ctx context.Context, harnessSessionID string) (Session, error) {
	session, err := scanSession(store.database.QueryRowContext(ctx, `SELECT `+sessionColumns+` FROM sessions WHERE harness_session_id = ? AND harness_session_id != ''`, harnessSessionID))
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	return session, err
}

func scanComputer(row rowScanner) (Computer, error) {
	var computer Computer
	var createdAt, updatedAt string
	err := row.Scan(&computer.ID, &computer.Name, &computer.Kind, &computer.Host, &computer.Port, &computer.Username, &computer.HostKey, &computer.Runtime, &computer.TokenHash, &createdAt, &updatedAt)
	if err != nil {
		return Computer{}, err
	}
	computer.CreatedAt = parseTime(createdAt)
	computer.UpdatedAt = parseTime(updatedAt)
	return computer, nil
}
