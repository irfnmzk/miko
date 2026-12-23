package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type AuthSession struct {
	ID         string
	TokenHash  string
	MemberID   string
	Name       string
	CreatedAt  time.Time
	LastSeenAt time.Time
}

const authSessionColumns = `id, token_hash, member_id, name, created_at, last_seen_at`

type PairingCode struct {
	CodeHash  string
	MemberID  string
	Role      string
	AppOnly   bool
	ExpiresAt time.Time
}

func (store *Store) CreatePairingCode(ctx context.Context, code PairingCode) error {
	_, err := store.database.ExecContext(ctx, `INSERT INTO pairing_codes (code_hash, member_id, role, app_only, expires_at) VALUES (?, ?, ?, ?, ?)`,
		code.CodeHash, code.MemberID, code.Role, code.AppOnly, formatTime(code.ExpiresAt))
	if err != nil {
		return fmt.Errorf("create pairing code: %w", err)
	}
	return nil
}

func (store *Store) TakePairingCode(ctx context.Context, codeHash string, now time.Time) (PairingCode, bool, error) {
	if _, err := store.database.ExecContext(ctx, `DELETE FROM pairing_codes WHERE expires_at < ?`, formatTime(now)); err != nil {
		return PairingCode{}, false, fmt.Errorf("drop old pairing codes: %w", err)
	}
	code := PairingCode{CodeHash: codeHash}
	var expiresAt string
	err := store.database.QueryRowContext(ctx,
		`DELETE FROM pairing_codes WHERE code_hash = ? RETURNING member_id, role, app_only, expires_at`, codeHash,
	).Scan(&code.MemberID, &code.Role, &code.AppOnly, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return PairingCode{}, false, nil
	}
	if err != nil {
		return PairingCode{}, false, fmt.Errorf("use pairing code: %w", err)
	}
	code.ExpiresAt = parseTime(expiresAt)
	return code, true, nil
}

func (store *Store) CreateAuthSession(ctx context.Context, session AuthSession) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO auth_sessions (`+authSessionColumns+`) VALUES (?, ?, ?, ?, ?, ?)`,
		session.ID, session.TokenHash, session.MemberID, session.Name, formatTime(session.CreatedAt), formatTime(session.LastSeenAt),
	)
	if err != nil {
		return fmt.Errorf("create auth session: %w", err)
	}
	return nil
}

func (store *Store) AuthSessionByToken(ctx context.Context, tokenHash string) (AuthSession, error) {
	session, err := scanAuthSession(store.database.QueryRowContext(ctx, `SELECT `+authSessionColumns+` FROM auth_sessions WHERE token_hash = ?`, tokenHash))
	if errors.Is(err, sql.ErrNoRows) {
		return AuthSession{}, ErrNotFound
	}
	if err != nil {
		return AuthSession{}, fmt.Errorf("read auth session: %w", err)
	}
	return session, nil
}

func (store *Store) AuthSessionsOf(ctx context.Context, memberID string) ([]AuthSession, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT `+authSessionColumns+` FROM auth_sessions WHERE member_id = ? ORDER BY last_seen_at DESC`, memberID)
	if err != nil {
		return nil, fmt.Errorf("list auth sessions: %w", err)
	}
	defer rows.Close()
	sessions := []AuthSession{}
	for rows.Next() {
		session, err := scanAuthSession(rows)
		if err != nil {
			return nil, fmt.Errorf("read auth session row: %w", err)
		}
		sessions = append(sessions, session)
	}
	return sessions, rows.Err()
}

func (store *Store) CountAuthSessions(ctx context.Context) (int, error) {
	var count int
	if err := store.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM auth_sessions`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count auth sessions: %w", err)
	}
	return count, nil
}

func (store *Store) TouchAuthSession(ctx context.Context, id string, seenAt time.Time) error {
	if _, err := store.database.ExecContext(ctx, `UPDATE auth_sessions SET last_seen_at = ? WHERE id = ?`, formatTime(seenAt), id); err != nil {
		return fmt.Errorf("touch auth session %s: %w", id, err)
	}
	return nil
}

func (store *Store) AuthSession(ctx context.Context, id string) (AuthSession, error) {
	session, err := scanAuthSession(store.database.QueryRowContext(ctx, `SELECT `+authSessionColumns+` FROM auth_sessions WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return AuthSession{}, ErrNotFound
	}
	if err != nil {
		return AuthSession{}, fmt.Errorf("read auth session %s: %w", id, err)
	}
	return session, nil
}

func (store *Store) DeleteAuthSession(ctx context.Context, id string) error {
	result, err := store.database.ExecContext(ctx, `DELETE FROM auth_sessions WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete auth session %s: %w", id, err)
	}
	return requireChange(result)
}

func scanAuthSession(row rowScanner) (AuthSession, error) {
	var session AuthSession
	var createdAt, lastSeenAt string
	if err := row.Scan(&session.ID, &session.TokenHash, &session.MemberID, &session.Name, &createdAt, &lastSeenAt); err != nil {
		return AuthSession{}, err
	}
	session.CreatedAt = parseTime(createdAt)
	session.LastSeenAt = parseTime(lastSeenAt)
	return session, nil
}
