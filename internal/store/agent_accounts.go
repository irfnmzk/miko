package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type AgentAccount struct {
	ID             string
	Label          string
	Email          string
	SealedKey      []byte
	Reserved       bool
	Plan           string
	Used           float64
	Included       float64
	Percent        float64
	ResetsOn       string
	CheckedAt      time.Time
	Problem        string
	ExhaustedUntil string
	CreatedAt      time.Time
}

type AccountUsage struct {
	Plan      string
	Used      float64
	Included  float64
	Percent   float64
	ResetsOn  string
	CheckedAt time.Time
	Problem   string
}

type AccountOwner struct {
	AccountID string
	OwnerID   string
	Name      string
}

const agentAccountColumns = `id, label, email, sealed_key, reserved, plan, used, included, percent, resets_on, checked_at, problem, exhausted_until, created_at`

func (store *Store) AgentAccounts(ctx context.Context) ([]AgentAccount, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT `+agentAccountColumns+` FROM agent_accounts ORDER BY created_at, label`)
	if err != nil {
		return nil, fmt.Errorf("list agent accounts: %w", err)
	}
	defer rows.Close()
	accounts := []AgentAccount{}
	for rows.Next() {
		account, err := scanAgentAccount(rows)
		if err != nil {
			return nil, fmt.Errorf("read agent account row: %w", err)
		}
		accounts = append(accounts, account)
	}
	return accounts, rows.Err()
}

func (store *Store) AgentAccount(ctx context.Context, id string) (AgentAccount, error) {
	account, err := scanAgentAccount(store.database.QueryRowContext(ctx, `SELECT `+agentAccountColumns+` FROM agent_accounts WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return AgentAccount{}, ErrNotFound
	}
	if err != nil {
		return AgentAccount{}, fmt.Errorf("read agent account %s: %w", id, err)
	}
	return account, nil
}

func (store *Store) CreateAgentAccount(ctx context.Context, account AgentAccount) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO agent_accounts (id, label, email, sealed_key, reserved, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		account.ID, account.Label, account.Email, account.SealedKey, account.Reserved, formatTime(account.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("create agent account: %w", err)
	}
	return nil
}

func (store *Store) DeleteAgentAccount(ctx context.Context, id string) error {
	result, err := store.database.ExecContext(ctx, `DELETE FROM agent_accounts WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete agent account %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) SetAgentAccountReserved(ctx context.Context, id string, reserved bool) error {
	result, err := store.database.ExecContext(ctx, `UPDATE agent_accounts SET reserved = ? WHERE id = ?`, reserved, id)
	if err != nil {
		return fmt.Errorf("reserve agent account %s: %w", id, err)
	}
	if err := requireChange(result); err != nil {
		return err
	}
	if !reserved {
		return nil
	}
	return store.releaseOwners(ctx, id)
}

func (store *Store) SetAgentAccountUsage(ctx context.Context, id string, usage AccountUsage) error {
	_, err := store.database.ExecContext(ctx,
		`UPDATE agent_accounts SET plan = ?, used = ?, included = ?, percent = ?, resets_on = ?, checked_at = ?, problem = ? WHERE id = ?`,
		usage.Plan, usage.Used, usage.Included, usage.Percent, usage.ResetsOn, formatTime(usage.CheckedAt), usage.Problem, id,
	)
	if err != nil {
		return fmt.Errorf("save usage of agent account %s: %w", id, err)
	}
	return nil
}

func (store *Store) SetAgentAccountExhausted(ctx context.Context, id string, until string) error {
	_, err := store.database.ExecContext(ctx, `UPDATE agent_accounts SET exhausted_until = ? WHERE id = ?`, until, id)
	if err != nil {
		return fmt.Errorf("mark agent account %s out of credits: %w", id, err)
	}
	return store.releaseOwners(ctx, id)
}

func (store *Store) AccountOfOwner(ctx context.Context, ownerID string) (string, error) {
	var accountID string
	err := store.database.QueryRowContext(ctx, `SELECT account_id FROM agent_account_owners WHERE owner_id = ?`, ownerID).Scan(&accountID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read account of %s: %w", ownerID, err)
	}
	return accountID, nil
}

func (store *Store) SetAccountOfOwner(ctx context.Context, ownerID string, accountID string) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO agent_account_owners (owner_id, account_id) VALUES (?, ?) ON CONFLICT (owner_id) DO UPDATE SET account_id = excluded.account_id`,
		ownerID, accountID,
	)
	if err != nil {
		return fmt.Errorf("give %s account %s: %w", ownerID, accountID, err)
	}
	return nil
}

func (store *Store) AccountOwners(ctx context.Context) ([]AccountOwner, error) {
	rows, err := store.database.QueryContext(ctx, `
		SELECT owners.account_id, owners.owner_id, COALESCE(bots.name, '')
		FROM agent_account_owners owners
		LEFT JOIN bots ON bots.id = owners.owner_id
		WHERE bots.id IS NULL OR bots.archived_at = ''
		ORDER BY bots.name`)
	if err != nil {
		return nil, fmt.Errorf("list account owners: %w", err)
	}
	defer rows.Close()
	owners := []AccountOwner{}
	for rows.Next() {
		var owner AccountOwner
		if err := rows.Scan(&owner.AccountID, &owner.OwnerID, &owner.Name); err != nil {
			return nil, fmt.Errorf("read account owner: %w", err)
		}
		owners = append(owners, owner)
	}
	return owners, rows.Err()
}

func (store *Store) releaseOwners(ctx context.Context, accountID string) error {
	_, err := store.database.ExecContext(ctx, `DELETE FROM agent_account_owners WHERE account_id = ?`, accountID)
	if err != nil {
		return fmt.Errorf("release owners of agent account %s: %w", accountID, err)
	}
	return nil
}

func scanAgentAccount(row rowScanner) (AgentAccount, error) {
	var account AgentAccount
	var checkedAt, createdAt string
	err := row.Scan(
		&account.ID, &account.Label, &account.Email, &account.SealedKey, &account.Reserved, &account.Plan,
		&account.Used, &account.Included, &account.Percent, &account.ResetsOn, &checkedAt, &account.Problem,
		&account.ExhaustedUntil, &createdAt,
	)
	account.CheckedAt = parseTime(checkedAt)
	account.CreatedAt = parseTime(createdAt)
	return account, err
}
