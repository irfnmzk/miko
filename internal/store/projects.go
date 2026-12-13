package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrDuplicate = errors.New("already exists")

type Project struct {
	ID        string
	Name      string
	Path      string
	CreatedAt time.Time
}

func (store *Store) CreateProject(ctx context.Context, project Project) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO projects (id, name, path, created_at) VALUES (?, ?, ?, ?)`,
		project.ID, project.Name, project.Path, formatTime(project.CreatedAt),
	)
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return ErrDuplicate
	}
	if err != nil {
		return fmt.Errorf("create project: %w", err)
	}
	return nil
}

func (store *Store) Project(ctx context.Context, id string) (Project, error) {
	row := store.database.QueryRowContext(ctx, `SELECT id, name, path, created_at FROM projects WHERE id = ?`, id)
	project, err := scanProject(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Project{}, ErrNotFound
	}
	if err != nil {
		return Project{}, fmt.Errorf("read project %s: %w", id, err)
	}
	return project, nil
}

func (store *Store) Projects(ctx context.Context) ([]Project, error) {
	rows, err := store.database.QueryContext(ctx, `SELECT id, name, path, created_at FROM projects ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()
	projects := []Project{}
	for rows.Next() {
		project, err := scanProject(rows)
		if err != nil {
			return nil, fmt.Errorf("read project row: %w", err)
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}

func (store *Store) DeleteProject(ctx context.Context, id string) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin project delete: %w", err)
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(ctx, `UPDATE sessions SET project_id = '' WHERE project_id = ?`, id); err != nil {
		return fmt.Errorf("detach sessions from project %s: %w", id, err)
	}
	result, err := transaction.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete project %s: %w", id, err)
	}
	if changed, _ := result.RowsAffected(); changed == 0 {
		return ErrNotFound
	}
	return transaction.Commit()
}

func (store *Store) CountProjectSessions(ctx context.Context, projectID string) (int, error) {
	var count int
	err := store.database.QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions WHERE project_id = ?`, projectID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count sessions of project %s: %w", projectID, err)
	}
	return count, nil
}

func scanProject(row rowScanner) (Project, error) {
	var project Project
	var createdAt string
	if err := row.Scan(&project.ID, &project.Name, &project.Path, &createdAt); err != nil {
		return Project{}, err
	}
	project.CreatedAt = parseTime(createdAt)
	return project, nil
}
