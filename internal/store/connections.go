package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Connection struct {
	ID        string
	OwnerID   string
	Name      string
	Title     string
	URL       string
	Icon      string
	Website   string
	AuthKind  string
	Status    string
	LastError string
	CreatedAt time.Time
	UpdatedAt time.Time
}

const connectionColumns = `id, owner_id, name, title, url, icon, website, auth_kind, status, last_error, created_at, updated_at`

func (store *Store) CreateConnection(ctx context.Context, connection Connection, secret []byte) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin create connection: %w", err)
	}
	defer transaction.Rollback()
	_, err = transaction.ExecContext(ctx,
		`INSERT INTO connections (`+connectionColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		connection.ID, connection.OwnerID, connection.Name, connection.Title, connection.URL, connection.Icon, connection.Website, connection.AuthKind,
		connection.Status, connection.LastError,
		formatTime(connection.CreatedAt), formatTime(connection.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create connection %s: %w", connection.Name, err)
	}
	if secret != nil {
		if _, err := transaction.ExecContext(ctx, `INSERT INTO connection_secrets (connection_id, ciphertext) VALUES (?, ?)`, connection.ID, secret); err != nil {
			return fmt.Errorf("save connection secret: %w", err)
		}
	}
	return transaction.Commit()
}

func (store *Store) UpdateConnection(ctx context.Context, connection Connection) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE connections SET title = ?, icon = ?, website = ?, auth_kind = ?, status = ?, last_error = ?, updated_at = ? WHERE id = ?`,
		connection.Title, connection.Icon, connection.Website, connection.AuthKind, connection.Status,
		connection.LastError, formatTime(connection.UpdatedAt), connection.ID,
	)
	if err != nil {
		return fmt.Errorf("update connection %s: %w", connection.ID, err)
	}
	return requireChange(result)
}

func (store *Store) DeleteConnection(ctx context.Context, id string) error {
	result, err := store.database.ExecContext(ctx, `DELETE FROM connections WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete connection %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) Connection(ctx context.Context, id string) (Connection, error) {
	return store.connectionWhere(ctx, `id = ?`, id)
}

func (store *Store) ConnectionByName(ctx context.Context, ownerID string, name string) (Connection, error) {
	return store.connectionWhere(ctx, `owner_id = ? AND name = ?`, ownerID, name)
}

func (store *Store) ConnectionByURL(ctx context.Context, ownerID string, url string) (Connection, error) {
	return store.connectionWhere(ctx, `owner_id = ? AND url = ?`, ownerID, url)
}

func (store *Store) connectionWhere(ctx context.Context, condition string, arguments ...any) (Connection, error) {
	connection, err := scanConnection(store.database.QueryRowContext(ctx, `SELECT `+connectionColumns+` FROM connections WHERE `+condition, arguments...))
	if errors.Is(err, sql.ErrNoRows) {
		return Connection{}, ErrNotFound
	}
	if err != nil {
		return Connection{}, fmt.Errorf("read connection %v: %w", arguments, err)
	}
	return connection, nil
}

func (store *Store) Connections(ctx context.Context, ownerID string) ([]Connection, error) {
	return store.queryConnections(ctx, `SELECT `+connectionColumns+` FROM connections WHERE owner_id = ? ORDER BY title COLLATE NOCASE`, ownerID)
}

func (store *Store) AllConnections(ctx context.Context) ([]Connection, error) {
	return store.queryConnections(ctx, `SELECT `+connectionColumns+` FROM connections ORDER BY title COLLATE NOCASE`)
}

func (store *Store) BotConnections(ctx context.Context, botID string) ([]Connection, error) {
	return store.queryConnections(ctx,
		`SELECT connections.id, connections.owner_id, connections.name, connections.title, connections.url, connections.icon, connections.website, connections.auth_kind,
		 connections.status, connections.last_error, connections.created_at, connections.updated_at
		 FROM connections
		 JOIN bot_connections ON bot_connections.connection_id = connections.id
		 WHERE bot_connections.bot_id = ? ORDER BY connections.title COLLATE NOCASE`, botID)
}

func (store *Store) queryConnections(ctx context.Context, query string, arguments ...any) ([]Connection, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list connections: %w", err)
	}
	defer rows.Close()
	connections := []Connection{}
	for rows.Next() {
		connection, err := scanConnection(rows)
		if err != nil {
			return nil, fmt.Errorf("read connection row: %w", err)
		}
		connections = append(connections, connection)
	}
	return connections, rows.Err()
}

func scanConnection(row rowScanner) (Connection, error) {
	var connection Connection
	var createdAt, updatedAt string
	err := row.Scan(&connection.ID, &connection.OwnerID, &connection.Name, &connection.Title, &connection.URL, &connection.Icon, &connection.Website,
		&connection.AuthKind, &connection.Status, &connection.LastError, &createdAt, &updatedAt)
	if err != nil {
		return Connection{}, err
	}
	connection.CreatedAt = parseTime(createdAt)
	connection.UpdatedAt = parseTime(updatedAt)
	return connection, nil
}

func (store *Store) ConnectionSecret(ctx context.Context, connectionID string) ([]byte, error) {
	var secret []byte
	err := store.database.QueryRowContext(ctx, `SELECT ciphertext FROM connection_secrets WHERE connection_id = ?`, connectionID).Scan(&secret)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read connection secret: %w", err)
	}
	return secret, nil
}

func (store *Store) SaveConnectionSecret(ctx context.Context, connectionID string, secret []byte) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO connection_secrets (connection_id, ciphertext) VALUES (?, ?)
		 ON CONFLICT (connection_id) DO UPDATE SET ciphertext = excluded.ciphertext`, connectionID, secret)
	if err != nil {
		return fmt.Errorf("save connection secret: %w", err)
	}
	return nil
}

func (store *Store) GrantConnection(ctx context.Context, botID string, connectionID string) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO bot_connections (bot_id, connection_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, botID, connectionID)
	if err != nil {
		return fmt.Errorf("grant connection %s to bot %s: %w", connectionID, botID, err)
	}
	return nil
}

func (store *Store) RevokeConnection(ctx context.Context, botID string, connectionID string) error {
	_, err := store.database.ExecContext(ctx, `DELETE FROM bot_connections WHERE bot_id = ? AND connection_id = ?`, botID, connectionID)
	if err != nil {
		return fmt.Errorf("revoke connection %s from bot %s: %w", connectionID, botID, err)
	}
	return nil
}

func (store *Store) ConnectionBots(ctx context.Context, connectionID string) ([]string, error) {
	rows, err := store.database.QueryContext(ctx,
		`SELECT bot_connections.bot_id FROM bot_connections JOIN bots ON bots.id = bot_connections.bot_id
		 WHERE bot_connections.connection_id = ? AND bots.archived_at = '' ORDER BY bots.created_at`, connectionID)
	if err != nil {
		return nil, fmt.Errorf("list bots of connection %s: %w", connectionID, err)
	}
	defer rows.Close()
	botIDs := []string{}
	for rows.Next() {
		var botID string
		if err := rows.Scan(&botID); err != nil {
			return nil, fmt.Errorf("read bot of connection: %w", err)
		}
		botIDs = append(botIDs, botID)
	}
	return botIDs, rows.Err()
}

func (store *Store) HasConnection(ctx context.Context, botID string, connectionID string) (bool, error) {
	var count int
	err := store.database.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM bot_connections WHERE bot_id = ? AND connection_id = ?`, botID, connectionID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check connection grant: %w", err)
	}
	return count > 0, nil
}
