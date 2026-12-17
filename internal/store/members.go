package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	RoleOwner  = "owner"
	RoleMember = "member"
)

type Member struct {
	ID             string
	Name           string
	Role           string
	CreditLimit    float64
	DollarLimit    float64
	BotLimit       int
	CPULimit       float64
	MemoryLimitMB  int
	ComputerLimit  int
	StorageLimitMB int
	RemovedAt      time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (member Member) IsOwner() bool {
	return member.Role == RoleOwner
}

func (member Member) Removed() bool {
	return !member.RemovedAt.IsZero()
}

type MemberLimits struct {
	CreditLimit    float64
	DollarLimit    float64
	BotLimit       int
	CPULimit       float64
	MemoryLimitMB  int
	ComputerLimit  int
	StorageLimitMB int
}

var DefaultMemberLimits = MemberLimits{BotLimit: 5, CPULimit: 2, MemoryLimitMB: 4096, ComputerLimit: 1, StorageLimitMB: 5120}

const memberColumns = `id, name, role, credit_limit, dollar_limit, bot_limit, cpu_limit, memory_limit_mb, computer_limit, storage_limit_mb, removed_at, created_at, updated_at`

func (store *Store) CreateMember(ctx context.Context, member Member) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin create member: %w", err)
	}
	defer transaction.Rollback()
	_, err = transaction.ExecContext(ctx,
		`INSERT INTO members (`+memberColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		member.ID, member.Name, member.Role, member.CreditLimit, member.DollarLimit, member.BotLimit, member.CPULimit, member.MemoryLimitMB, member.ComputerLimit, member.StorageLimitMB,
		optionalTime(member.RemovedAt), formatTime(member.CreatedAt), formatTime(member.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create member: %w", err)
	}
	if member.IsOwner() {
		if _, err := transaction.ExecContext(ctx, `UPDATE computers SET owner_id = ? WHERE owner_id = ''`, member.ID); err != nil {
			return fmt.Errorf("give unowned computers to the owner: %w", err)
		}
	}
	return transaction.Commit()
}

func (store *Store) Member(ctx context.Context, id string) (Member, error) {
	member, err := scanMember(store.database.QueryRowContext(ctx, `SELECT `+memberColumns+` FROM members WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Member{}, ErrNotFound
	}
	if err != nil {
		return Member{}, fmt.Errorf("read member %s: %w", id, err)
	}
	return member, nil
}

func (store *Store) WorkspaceOwner(ctx context.Context) (Member, error) {
	member, err := scanMember(store.database.QueryRowContext(ctx, `SELECT `+memberColumns+` FROM members WHERE role = ? AND removed_at = '' ORDER BY created_at LIMIT 1`, RoleOwner))
	if errors.Is(err, sql.ErrNoRows) {
		return Member{}, ErrNotFound
	}
	if err != nil {
		return Member{}, fmt.Errorf("read workspace owner: %w", err)
	}
	return member, nil
}

func (store *Store) Members(ctx context.Context) ([]Member, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT `+memberColumns+` FROM members WHERE removed_at = '' ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	defer rows.Close()
	members := []Member{}
	for rows.Next() {
		member, err := scanMember(rows)
		if err != nil {
			return nil, fmt.Errorf("read member row: %w", err)
		}
		members = append(members, member)
	}
	return members, rows.Err()
}

func (store *Store) MemberNameTaken(ctx context.Context, name string, exceptID string) (bool, error) {
	var count int
	err := store.database.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM members WHERE removed_at = '' AND id != ? AND lower(name) = lower(?)`, exceptID, name,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check member name: %w", err)
	}
	return count > 0, nil
}

func (store *Store) RenameMember(ctx context.Context, id string, name string, updatedAt time.Time) error {
	result, err := store.database.ExecContext(ctx, `UPDATE members SET name = ?, updated_at = ? WHERE id = ?`, name, formatTime(updatedAt), id)
	if err != nil {
		return fmt.Errorf("rename member %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) SetMemberLimits(ctx context.Context, id string, limits MemberLimits, updatedAt time.Time) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE members SET credit_limit = ?, dollar_limit = ?, bot_limit = ?, cpu_limit = ?, memory_limit_mb = ?, computer_limit = ?, storage_limit_mb = ?, updated_at = ? WHERE id = ?`,
		limits.CreditLimit, limits.DollarLimit, limits.BotLimit, limits.CPULimit, limits.MemoryLimitMB, limits.ComputerLimit, limits.StorageLimitMB, formatTime(updatedAt), id,
	)
	if err != nil {
		return fmt.Errorf("set member limits %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) MarkMemberRemoved(ctx context.Context, id string, removedAt time.Time) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin remove member: %w", err)
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(ctx, `UPDATE members SET removed_at = ?, updated_at = ? WHERE id = ?`, formatTime(removedAt), formatTime(removedAt), id); err != nil {
		return fmt.Errorf("remove member %s: %w", id, err)
	}
	cleanups := []string{
		`DELETE FROM auth_sessions WHERE member_id = ?`,
		`DELETE FROM pairing_codes WHERE member_id = ?`,
		`DELETE FROM group_people WHERE member_id = ?`,
	}
	for _, cleanup := range cleanups {
		if _, err := transaction.ExecContext(ctx, cleanup, id); err != nil {
			return fmt.Errorf("remove member %s: %w", id, err)
		}
	}
	return transaction.Commit()
}

func (store *Store) WorkspaceSetting(ctx context.Context, key string) (string, error) {
	var value string
	err := store.database.QueryRowContext(ctx, `SELECT value FROM workspace_settings WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read workspace setting %s: %w", key, err)
	}
	return value, nil
}

func (store *Store) SetWorkspaceSetting(ctx context.Context, key string, value string) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO workspace_settings (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value`, key, value,
	)
	if err != nil {
		return fmt.Errorf("save workspace setting %s: %w", key, err)
	}
	return nil
}

func scanMember(row rowScanner) (Member, error) {
	var member Member
	var removedAt, createdAt, updatedAt string
	err := row.Scan(&member.ID, &member.Name, &member.Role, &member.CreditLimit, &member.DollarLimit, &member.BotLimit, &member.CPULimit,
		&member.MemoryLimitMB, &member.ComputerLimit, &member.StorageLimitMB, &removedAt, &createdAt, &updatedAt)
	if err != nil {
		return Member{}, err
	}
	member.RemovedAt = parseTime(removedAt)
	member.CreatedAt = parseTime(createdAt)
	member.UpdatedAt = parseTime(updatedAt)
	return member, nil
}

type MemberUsage struct {
	Credits      float64
	Dollars      float64
	Bots         int
	CPUs         float64
	MemoryMB     int
	Computers    int
	StorageBytes int64
}

func (store *Store) MemberUsage(ctx context.Context, memberID string, since time.Time) (MemberUsage, error) {
	var usage MemberUsage
	err := store.database.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(CASE WHEN unit = ? THEN amount END), 0), COALESCE(SUM(CASE WHEN unit = ? THEN amount END), 0)
		 FROM turn_costs WHERE member_id = ? AND created_at >= ?`, UnitCredits, UnitDollars, memberID, formatTime(since),
	).Scan(&usage.Credits, &usage.Dollars)
	if err != nil {
		return MemberUsage{}, fmt.Errorf("sum member spend: %w", err)
	}
	err = store.database.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM bots WHERE owner_id = ? AND archived_at = ''`, memberID,
	).Scan(&usage.Bots)
	if err != nil {
		return MemberUsage{}, fmt.Errorf("count member bots: %w", err)
	}
	err = store.database.QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(SUM(cpus), 0), COALESCE(SUM(memory_mb), 0) FROM computers
		 WHERE owner_id = ? AND archived_at = '' AND released_at = '' AND machine_id != ''`, memberID,
	).Scan(&usage.Computers, &usage.CPUs, &usage.MemoryMB)
	if err != nil {
		return MemberUsage{}, fmt.Errorf("sum member computers: %w", err)
	}
	usage.StorageBytes, err = store.MemberStorageBytes(ctx, memberID)
	if err != nil {
		return MemberUsage{}, err
	}
	return usage, nil
}
