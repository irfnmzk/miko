package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	LocalMachineID = "local"
	CloudMachineID = "cloud"
)

type Machine struct {
	ID        string
	Name      string
	Kind      string
	Host      string
	Port      int
	Username  string
	HostKey   string
	Runtime   string
	CPUs      float64
	MemoryMB  int
	CreatedAt time.Time
	UpdatedAt time.Time
}

const machineColumns = `id, name, kind, host, port, username, host_key, runtime, cpus, memory_mb, created_at, updated_at`

func (store *Store) Machines(ctx context.Context) ([]Machine, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT `+machineColumns+` FROM machines ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list machines: %w", err)
	}
	defer rows.Close()
	machines := []Machine{}
	for rows.Next() {
		machine, err := scanMachine(rows)
		if err != nil {
			return nil, fmt.Errorf("read machine row: %w", err)
		}
		machines = append(machines, machine)
	}
	return machines, rows.Err()
}

func (store *Store) Machine(ctx context.Context, id string) (Machine, error) {
	machine, err := scanMachine(store.database.QueryRowContext(ctx, `SELECT `+machineColumns+` FROM machines WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Machine{}, ErrNotFound
	}
	if err != nil {
		return Machine{}, fmt.Errorf("read machine %s: %w", id, err)
	}
	return machine, nil
}

func (store *Store) CreateMachine(ctx context.Context, machine Machine) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO machines (`+machineColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		machine.ID, machine.Name, machine.Kind, machine.Host, machine.Port, machine.Username, machine.HostKey, machine.Runtime,
		machine.CPUs, machine.MemoryMB, formatTime(machine.CreatedAt), formatTime(machine.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create machine: %w", err)
	}
	return nil
}

func (store *Store) EnsureLocalMachine(ctx context.Context, runtime string, now time.Time) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO machines (id, name, kind, runtime, created_at, updated_at) VALUES (?, 'This machine', 'local', ?, ?, ?)
		 ON CONFLICT (id) DO UPDATE SET runtime = excluded.runtime`,
		LocalMachineID, runtime, formatTime(now), formatTime(now),
	)
	if err != nil {
		return fmt.Errorf("add this machine: %w", err)
	}
	return nil
}

func (store *Store) EnsureCloudMachine(ctx context.Context, now time.Time) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO machines (id, name, kind, created_at, updated_at) VALUES (?, 'Kiro cloud', 'cloud', ?, ?)
		 ON CONFLICT DO NOTHING`,
		CloudMachineID, formatTime(now), formatTime(now),
	)
	if err != nil {
		return fmt.Errorf("add the cloud machine: %w", err)
	}
	return nil
}

func (store *Store) SaveMachineCapacity(ctx context.Context, id string, cpus float64, memoryMB int) error {
	_, err := store.database.ExecContext(ctx, `UPDATE machines SET cpus = ?, memory_mb = ? WHERE id = ?`, cpus, memoryMB, id)
	if err != nil {
		return fmt.Errorf("save capacity of machine %s: %w", id, err)
	}
	return nil
}

func (store *Store) DeleteMachine(ctx context.Context, id string) error {
	result, err := store.database.ExecContext(ctx, `DELETE FROM machines WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete machine %s: %w", id, err)
	}
	return requireChange(result)
}

func scanMachine(row rowScanner) (Machine, error) {
	var machine Machine
	var createdAt, updatedAt string
	err := row.Scan(&machine.ID, &machine.Name, &machine.Kind, &machine.Host, &machine.Port, &machine.Username, &machine.HostKey, &machine.Runtime, &machine.CPUs, &machine.MemoryMB, &createdAt, &updatedAt)
	if err != nil {
		return Machine{}, err
	}
	machine.CreatedAt = parseTime(createdAt)
	machine.UpdatedAt = parseTime(updatedAt)
	return machine, nil
}
