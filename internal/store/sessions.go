package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Session struct {
	ID               string
	Title            string
	Location         string
	Cwd              string
	HarnessSessionID string
	Harness          string
	Model            string
	ModelOptions     string
	BotID            string
	ContextPercent   float64
	HandoffPending   bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

const sessionColumns = `id, title, location, cwd, harness_session_id, harness, model, model_options, bot_id, created_at, updated_at, context_percent, handoff_pending`

func (store *Store) CreateSession(ctx context.Context, session Session) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO sessions (`+sessionColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		session.ID, session.Title, session.Location, session.Cwd, session.HarnessSessionID,
		session.Harness, session.Model, session.ModelOptions, session.BotID,
		formatTime(session.CreatedAt), formatTime(session.UpdatedAt), session.ContextPercent, session.HandoffPending,
	)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

func (store *Store) Session(ctx context.Context, id string) (Session, error) {
	row := store.database.QueryRowContext(ctx, `SELECT `+sessionColumns+` FROM sessions WHERE id = ?`, id)
	session, err := scanSession(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, fmt.Errorf("read session %s: %w", id, err)
	}
	return session, nil
}

func (store *Store) Sessions(ctx context.Context) ([]Session, error) {
	return store.querySessions(ctx, `SELECT `+sessionColumns+` FROM sessions ORDER BY updated_at DESC`)
}

func (store *Store) SessionsVisibleTo(ctx context.Context, memberID string) ([]Session, error) {
	return store.querySessions(ctx,
		`SELECT `+sessionColumns+` FROM sessions WHERE id IN (
			SELECT sessions.id FROM sessions JOIN bots ON bots.id = sessions.bot_id WHERE bots.owner_id = ?
			UNION
			SELECT sessions.id FROM sessions JOIN bots ON bots.id = sessions.bot_id
			JOIN bot_shares ON bot_shares.bot_id = bots.id
			WHERE bot_shares.member_id = ? OR bot_shares.member_id = ?
			UNION
			SELECT groups.session_id FROM groups JOIN group_people ON group_people.group_id = groups.id WHERE group_people.member_id = ?
		) ORDER BY updated_at DESC`, memberID, memberID, ShareEveryone, memberID)
}

func (store *Store) querySessions(ctx context.Context, query string, arguments ...any) ([]Session, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()
	sessions := []Session{}
	for rows.Next() {
		session, err := scanSession(rows)
		if err != nil {
			return nil, fmt.Errorf("read session row: %w", err)
		}
		sessions = append(sessions, session)
	}
	return sessions, rows.Err()
}

func (store *Store) SetSessionTitle(ctx context.Context, id string, title string) error {
	return store.updateSession(ctx, `UPDATE sessions SET title = ? WHERE id = ?`, title, id)
}

func (store *Store) SetHarnessSessionID(ctx context.Context, id string, harnessSessionID string) error {
	return store.updateSession(ctx, `UPDATE sessions SET harness_session_id = ?, context_percent = 0 WHERE id = ?`, harnessSessionID, id)
}

func (store *Store) SetContextPercent(ctx context.Context, harnessSessionID string, percent float64) error {
	_, err := store.database.ExecContext(ctx, `UPDATE sessions SET context_percent = ? WHERE harness_session_id = ?`, percent, harnessSessionID)
	if err != nil {
		return fmt.Errorf("save context usage: %w", err)
	}
	return nil
}

func (store *Store) TouchSession(ctx context.Context, id string, moment time.Time) error {
	return store.updateSession(ctx, `UPDATE sessions SET updated_at = ? WHERE id = ?`, formatTime(moment), id)
}

func (store *Store) SetSelection(ctx context.Context, id string, harness string, model string, modelOptions string) error {
	result, err := store.database.ExecContext(ctx, `UPDATE sessions SET harness = ?, model = ?, model_options = ? WHERE id = ?`, harness, model, modelOptions, id)
	if err != nil {
		return fmt.Errorf("update session %s: %w", id, err)
	}
	if changed, err := result.RowsAffected(); err != nil || changed == 0 {
		return ErrNotFound
	}
	return nil
}

func (store *Store) SwitchHarness(ctx context.Context, id string, harness string, model string, modelOptions string) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE sessions SET harness = ?, model = ?, model_options = ?, harness_session_id = '', context_percent = 0, handoff_pending = 1
		 WHERE id = ?`, harness, model, modelOptions, id)
	if err != nil {
		return fmt.Errorf("switch harness of session %s: %w", id, err)
	}
	if changed, err := result.RowsAffected(); err != nil || changed == 0 {
		return ErrNotFound
	}
	return nil
}

func (store *Store) ClearHandoffPending(ctx context.Context, id string) error {
	return store.updateSession(ctx, `UPDATE sessions SET handoff_pending = ? WHERE id = ?`, false, id)
}

func (store *Store) SetTurnRunning(ctx context.Context, id string, running bool) error {
	return store.updateSession(ctx, `UPDATE sessions SET turn_running = ? WHERE id = ?`, running, id)
}

func (store *Store) SessionsWithRunningTurns(ctx context.Context) ([]string, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT id FROM sessions WHERE turn_running = 1`)
	if err != nil {
		return nil, fmt.Errorf("list sessions with running turns: %w", err)
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("read session id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (store *Store) updateSession(ctx context.Context, statement string, value any, id string) error {
	result, err := store.database.ExecContext(ctx, statement, value, id)
	if err != nil {
		return fmt.Errorf("update session %s: %w", id, err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update session %s: %w", id, err)
	}
	if changed == 0 {
		return ErrNotFound
	}
	return nil
}

type rowScanner interface {
	Scan(destinations ...any) error
}

func scanSession(row rowScanner) (Session, error) {
	var session Session
	var createdAt, updatedAt string
	err := row.Scan(
		&session.ID, &session.Title, &session.Location, &session.Cwd, &session.HarnessSessionID,
		&session.Harness, &session.Model, &session.ModelOptions,
		&session.BotID, &createdAt, &updatedAt, &session.ContextPercent, &session.HandoffPending,
	)
	if err != nil {
		return Session{}, err
	}
	session.CreatedAt = parseTime(createdAt)
	session.UpdatedAt = parseTime(updatedAt)
	return session, nil
}
