package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	BuiltInComputerID = "built-in"
	ThisPCID          = "this-pc"
	ComputerKindPC    = "pc"
)

type Computer struct {
	ID             string
	OwnerID        string
	Name           string
	Kind           string
	MachineID      string
	CPUs           float64
	MemoryMB       int
	HostKey        string
	TokenHash      string
	JoinHash       string
	JoinExpiresAt  time.Time
	AgentImage     string
	SandboxID      string
	SandboxAccount string
	SandboxHostKey string
	ReleasedAt     time.Time
	ArchivedAt     time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (computer Computer) Standalone() bool {
	return computer.MachineID == "" && !computer.PC()
}

func (computer Computer) PC() bool {
	return computer.Kind == ComputerKindPC
}

func (computer Computer) Released() bool {
	return !computer.ReleasedAt.IsZero()
}

func (computer Computer) Archived() bool {
	return !computer.ArchivedAt.IsZero()
}

const computerColumns = `id, owner_id, name, kind, machine_id, cpus, memory_mb, host_key, token_hash, join_hash, join_expires_at, agent_image, sandbox_id, sandbox_account, sandbox_host_key, released_at, archived_at, created_at, updated_at`

func (store *Store) Computers(ctx context.Context) ([]Computer, error) {
	return store.queryComputers(ctx, `SELECT `+computerColumns+` FROM computers ORDER BY created_at`)
}

func (store *Store) ComputersOnMachine(ctx context.Context, machineID string) ([]Computer, error) {
	return store.queryComputers(ctx, `SELECT `+computerColumns+` FROM computers WHERE machine_id = ? ORDER BY created_at`, machineID)
}

func (store *Store) queryComputers(ctx context.Context, query string, arguments ...any) ([]Computer, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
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
	return store.oneComputer(ctx, `SELECT `+computerColumns+` FROM computers WHERE id = ?`, id)
}

func (store *Store) ComputerByName(ctx context.Context, name string) (Computer, error) {
	return store.oneComputer(ctx, `SELECT `+computerColumns+` FROM computers WHERE name = ? COLLATE NOCASE`, name)
}

func (store *Store) ComputerByToken(ctx context.Context, tokenHash string) (Computer, error) {
	if tokenHash == "" {
		return Computer{}, ErrNotFound
	}
	return store.oneComputer(ctx, `SELECT `+computerColumns+` FROM computers WHERE token_hash = ?`, tokenHash)
}

func (store *Store) ComputerByJoinToken(ctx context.Context, joinHash string) (Computer, error) {
	if joinHash == "" {
		return Computer{}, ErrNotFound
	}
	return store.oneComputer(ctx, `SELECT `+computerColumns+` FROM computers WHERE join_hash = ?`, joinHash)
}

func (store *Store) oneComputer(ctx context.Context, query string, argument string) (Computer, error) {
	computer, err := scanComputer(store.database.QueryRowContext(ctx, query, argument))
	if errors.Is(err, sql.ErrNoRows) {
		return Computer{}, ErrNotFound
	}
	if err != nil {
		return Computer{}, fmt.Errorf("read computer %s: %w", argument, err)
	}
	return computer, nil
}

func (store *Store) CreateComputer(ctx context.Context, computer Computer) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO computers (`+computerColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		computer.ID, computer.OwnerID, computer.Name, computer.Kind, computer.MachineID, computer.CPUs, computer.MemoryMB, computer.HostKey, computer.TokenHash,
		computer.JoinHash, optionalTime(computer.JoinExpiresAt), computer.AgentImage, computer.SandboxID, computer.SandboxAccount, computer.SandboxHostKey, optionalTime(computer.ReleasedAt), optionalTime(computer.ArchivedAt),
		formatTime(computer.CreatedAt), formatTime(computer.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create computer: %w", err)
	}
	return nil
}

func (store *Store) UpdateComputer(ctx context.Context, computer Computer) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE computers SET owner_id = ?, name = ?, cpus = ?, memory_mb = ?, host_key = ?, token_hash = ?, join_hash = ?, join_expires_at = ?, agent_image = ?, sandbox_id = ?, sandbox_account = ?, sandbox_host_key = ?, released_at = ?, archived_at = ?, updated_at = ? WHERE id = ?`,
		computer.OwnerID, computer.Name, computer.CPUs, computer.MemoryMB, computer.HostKey, computer.TokenHash, computer.JoinHash,
		optionalTime(computer.JoinExpiresAt), computer.AgentImage, computer.SandboxID, computer.SandboxAccount, computer.SandboxHostKey, optionalTime(computer.ReleasedAt), optionalTime(computer.ArchivedAt), formatTime(computer.UpdatedAt), computer.ID,
	)
	if err != nil {
		return fmt.Errorf("update computer %s: %w", computer.ID, err)
	}
	return requireChange(result)
}

func (store *Store) EnsureThisPC(ctx context.Context, now time.Time) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO computers (id, owner_id, name, kind, created_at, updated_at) VALUES (?, '', 'This PC', ?, ?, ?)
		 ON CONFLICT (id) DO UPDATE SET archived_at = ''`,
		ThisPCID, ComputerKindPC, formatTime(now), formatTime(now),
	)
	if err != nil {
		return fmt.Errorf("add this pc: %w", err)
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
	if computerID == "" {
		return []string{}, nil
	}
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
	var joinExpiresAt, releasedAt, archivedAt, createdAt, updatedAt string
	err := row.Scan(&computer.ID, &computer.OwnerID, &computer.Name, &computer.Kind, &computer.MachineID, &computer.CPUs, &computer.MemoryMB, &computer.HostKey, &computer.TokenHash,
		&computer.JoinHash, &joinExpiresAt, &computer.AgentImage, &computer.SandboxID, &computer.SandboxAccount, &computer.SandboxHostKey, &releasedAt, &archivedAt, &createdAt, &updatedAt)
	if err != nil {
		return Computer{}, err
	}
	computer.JoinExpiresAt = parseTime(joinExpiresAt)
	computer.ReleasedAt = parseTime(releasedAt)
	computer.ArchivedAt = parseTime(archivedAt)
	computer.CreatedAt = parseTime(createdAt)
	computer.UpdatedAt = parseTime(updatedAt)
	return computer, nil
}
