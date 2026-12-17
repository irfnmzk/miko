package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type ModelEndpoint struct {
	ID              string
	Name            string
	BaseURL         string
	Provider        string
	SealedKey       []byte
	ModelsCheckedAt time.Time
	Problem         string
	CreatedAt       time.Time
}

const modelEndpointColumns = `id, name, base_url, provider, sealed_key, models_checked_at, problem, created_at`

func (store *Store) ModelEndpoints(ctx context.Context) ([]ModelEndpoint, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT `+modelEndpointColumns+` FROM model_endpoints ORDER BY created_at, name`)
	if err != nil {
		return nil, fmt.Errorf("list model endpoints: %w", err)
	}
	defer rows.Close()
	endpoints := []ModelEndpoint{}
	for rows.Next() {
		endpoint, err := scanModelEndpoint(rows)
		if err != nil {
			return nil, fmt.Errorf("read model endpoint row: %w", err)
		}
		endpoints = append(endpoints, endpoint)
	}
	return endpoints, rows.Err()
}

func (store *Store) ModelEndpoint(ctx context.Context, id string) (ModelEndpoint, error) {
	endpoint, err := scanModelEndpoint(store.database.QueryRowContext(ctx, `SELECT `+modelEndpointColumns+` FROM model_endpoints WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ModelEndpoint{}, ErrNotFound
	}
	if err != nil {
		return ModelEndpoint{}, fmt.Errorf("read model endpoint %s: %w", id, err)
	}
	return endpoint, nil
}

func (store *Store) CreateModelEndpoint(ctx context.Context, endpoint ModelEndpoint) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO model_endpoints (id, name, base_url, provider, sealed_key, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		endpoint.ID, endpoint.Name, endpoint.BaseURL, endpoint.Provider, endpoint.SealedKey, formatTime(endpoint.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("create model endpoint: %w", err)
	}
	return nil
}

func (store *Store) DeleteModelEndpoint(ctx context.Context, id string) error {
	result, err := store.database.ExecContext(ctx, `DELETE FROM model_endpoints WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete model endpoint %s: %w", id, err)
	}
	return requireChange(result)
}

func (store *Store) SetModelEndpointChecked(ctx context.Context, id string, checkedAt time.Time, problem string) error {
	_, err := store.database.ExecContext(ctx,
		`UPDATE model_endpoints SET models_checked_at = ?, problem = ? WHERE id = ?`, formatTime(checkedAt), problem, id,
	)
	if err != nil {
		return fmt.Errorf("mark model endpoint %s checked: %w", id, err)
	}
	return nil
}

func scanModelEndpoint(row rowScanner) (ModelEndpoint, error) {
	var endpoint ModelEndpoint
	var checkedAt, createdAt string
	err := row.Scan(&endpoint.ID, &endpoint.Name, &endpoint.BaseURL, &endpoint.Provider, &endpoint.SealedKey, &checkedAt, &endpoint.Problem, &createdAt)
	endpoint.ModelsCheckedAt = parseTime(checkedAt)
	endpoint.CreatedAt = parseTime(createdAt)
	return endpoint, err
}
