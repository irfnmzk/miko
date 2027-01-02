package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Secret struct {
	ID         string
	OwnerID    string
	Name       string
	Site       string
	Fields     string
	Ciphertext []byte
	LastUsedAt time.Time
	LastUsedBy string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type SecretUse struct {
	ID         string
	OwnerID    string
	SecretID   string
	SecretName string
	BotID      string
	Kind       string
	Approval   string
	CreatedAt  time.Time
}

const secretColumns = `id, owner_id, name, site, fields, ciphertext, last_used_at, last_used_by, created_at, updated_at`

func (store *Store) SaveSecret(ctx context.Context, secret Secret) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO secrets (`+secretColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (owner_id, name) DO UPDATE SET site = excluded.site, fields = excluded.fields, ciphertext = excluded.ciphertext, updated_at = excluded.updated_at`,
		secret.ID, secret.OwnerID, secret.Name, secret.Site, secret.Fields, secret.Ciphertext,
		optionalTime(secret.LastUsedAt), secret.LastUsedBy, formatTime(secret.CreatedAt), formatTime(secret.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("save secret %s: %w", secret.Name, err)
	}
	return nil
}

func (store *Store) DeleteSecret(ctx context.Context, ownerID string, id string) error {
	result, err := store.database.ExecContext(ctx, `DELETE FROM secrets WHERE owner_id = ? AND id = ?`, ownerID, id)
	if err != nil {
		return fmt.Errorf("delete secret %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) DeleteSecretsOf(ctx context.Context, ownerID string) error {
	if _, err := store.database.ExecContext(ctx, `DELETE FROM secrets WHERE owner_id = ?`, ownerID); err != nil {
		return fmt.Errorf("delete secrets of %s: %w", ownerID, err)
	}
	return nil
}

func (store *Store) SecretByID(ctx context.Context, ownerID string, id string) (Secret, error) {
	return store.secretWhere(ctx, `owner_id = ? AND id = ?`, ownerID, id)
}

func (store *Store) SecretByName(ctx context.Context, ownerID string, name string) (Secret, error) {
	return store.secretWhere(ctx, `owner_id = ? AND name = ?`, ownerID, name)
}

func (store *Store) secretWhere(ctx context.Context, condition string, arguments ...any) (Secret, error) {
	secret, err := scanSecret(store.database.QueryRowContext(ctx, `SELECT `+secretColumns+` FROM secrets WHERE `+condition, arguments...))
	if errors.Is(err, sql.ErrNoRows) {
		return Secret{}, ErrNotFound
	}
	if err != nil {
		return Secret{}, fmt.Errorf("read secret: %w", err)
	}
	return secret, nil
}

func (store *Store) SecretsOf(ctx context.Context, ownerID string) ([]Secret, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT `+secretColumns+` FROM secrets WHERE owner_id = ? ORDER BY name`, ownerID)
	if err != nil {
		return nil, fmt.Errorf("list secrets: %w", err)
	}
	defer rows.Close()
	secrets := []Secret{}
	for rows.Next() {
		secret, err := scanSecret(rows)
		if err != nil {
			return nil, fmt.Errorf("read secret: %w", err)
		}
		secrets = append(secrets, secret)
	}
	return secrets, rows.Err()
}

func scanSecret(row rowScanner) (Secret, error) {
	var secret Secret
	var lastUsedAt, createdAt, updatedAt string
	err := row.Scan(&secret.ID, &secret.OwnerID, &secret.Name, &secret.Site, &secret.Fields, &secret.Ciphertext,
		&lastUsedAt, &secret.LastUsedBy, &createdAt, &updatedAt)
	if err != nil {
		return Secret{}, err
	}
	secret.LastUsedAt = parseTime(lastUsedAt)
	secret.CreatedAt = parseTime(createdAt)
	secret.UpdatedAt = parseTime(updatedAt)
	return secret, nil
}

func (store *Store) AddSecretUse(ctx context.Context, use SecretUse) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin secret use: %w", err)
	}
	defer transaction.Rollback()
	_, err = transaction.ExecContext(ctx,
		`INSERT INTO secret_uses (id, owner_id, secret_id, secret_name, bot_id, kind, approval, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		use.ID, use.OwnerID, use.SecretID, use.SecretName, use.BotID, use.Kind, use.Approval, formatTime(use.CreatedAt))
	if err != nil {
		return fmt.Errorf("record secret use: %w", err)
	}
	if use.Approval != "rejected" {
		_, err = transaction.ExecContext(ctx, `UPDATE secrets SET last_used_at = ?, last_used_by = ? WHERE id = ?`, formatTime(use.CreatedAt), use.BotID, use.SecretID)
		if err != nil {
			return fmt.Errorf("mark secret used: %w", err)
		}
	}
	return transaction.Commit()
}

func (store *Store) SecretUsesOf(ctx context.Context, ownerID string, limit int) ([]SecretUse, error) {
	uses, _, err := store.SecretUsesPageOf(ctx, ownerID, "", limit)
	return uses, err
}

func (store *Store) SecretUsesPageOf(
	ctx context.Context,
	ownerID string,
	beforeID string,
	limit int,
) ([]SecretUse, bool, error) {
	query := `SELECT id, owner_id, secret_id, secret_name, bot_id, kind, approval, created_at FROM secret_uses WHERE owner_id = ?`
	arguments := []any{ownerID}
	if beforeID != "" {
		cursor, err := store.secretUse(ctx, ownerID, beforeID)
		if err != nil {
			return nil, false, err
		}
		query += ` AND (created_at < ? OR (created_at = ? AND id < ?))`
		arguments = append(arguments, formatTime(cursor.CreatedAt), formatTime(cursor.CreatedAt), cursor.ID)
	}
	query += ` ORDER BY created_at DESC, id DESC LIMIT ?`
	rows, err := store.database.QueryContext(ctx, query, append(arguments, limit+1)...)
	if err != nil {
		return nil, false, fmt.Errorf("list secret uses: %w", err)
	}
	defer rows.Close()
	uses := []SecretUse{}
	for rows.Next() {
		use, err := scanSecretUse(rows)
		if err != nil {
			return nil, false, err
		}
		uses = append(uses, use)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	hasOlder := len(uses) > limit
	if hasOlder {
		uses = uses[:limit]
	}
	return uses, hasOlder, nil
}

func (store *Store) secretUse(ctx context.Context, ownerID string, id string) (SecretUse, error) {
	use, err := scanSecretUse(store.database.QueryRowContext(
		ctx,
		`SELECT id, owner_id, secret_id, secret_name, bot_id, kind, approval, created_at FROM secret_uses WHERE owner_id = ? AND id = ?`,
		ownerID,
		id,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return SecretUse{}, ErrNotFound
	}
	if err != nil {
		return SecretUse{}, fmt.Errorf("read secret use: %w", err)
	}
	return use, nil
}

func scanSecretUse(row rowScanner) (SecretUse, error) {
	var use SecretUse
	var createdAt string
	if err := row.Scan(&use.ID, &use.OwnerID, &use.SecretID, &use.SecretName, &use.BotID, &use.Kind, &use.Approval, &createdAt); err != nil {
		return SecretUse{}, fmt.Errorf("read secret use: %w", err)
	}
	use.CreatedAt = parseTime(createdAt)
	return use, nil
}

func (store *Store) AlwaysAllowSecrets(ctx context.Context, botID string) (bool, error) {
	var allow bool
	err := store.database.QueryRowContext(ctx, `SELECT always_allow FROM bot_secret_access WHERE bot_id = ?`, botID).Scan(&allow)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read secret access of %s: %w", botID, err)
	}
	return allow, nil
}

func (store *Store) SetAlwaysAllowSecrets(ctx context.Context, botID string, allow bool) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO bot_secret_access (bot_id, always_allow) VALUES (?, ?) ON CONFLICT (bot_id) DO UPDATE SET always_allow = excluded.always_allow`,
		botID, allow)
	if err != nil {
		return fmt.Errorf("save secret access of %s: %w", botID, err)
	}
	return nil
}
