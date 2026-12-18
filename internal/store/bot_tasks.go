package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type TaskStatus string

const (
	TaskTodo    TaskStatus = "todo"
	TaskWorking TaskStatus = "working"
	TaskReview  TaskStatus = "review"
	TaskBlocked TaskStatus = "blocked"
	TaskDone    TaskStatus = "done"
	TaskDropped TaskStatus = "dropped"
)

func (status TaskStatus) Closed() bool {
	return status == TaskDone || status == TaskDropped
}

type BotTask struct {
	ID        string
	BotID     string
	GroupID   string
	Title     string
	Notes     string
	Summary   string
	Branch    string
	Status    TaskStatus
	WakeAt    time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

const botTaskColumns = `id, COALESCE(bot_id, ''), COALESCE(group_id, ''), title, notes, summary, branch, status, wake_at, created_at, updated_at`

func (store *Store) CreateBotTask(ctx context.Context, task BotTask) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO bot_tasks (id, bot_id, group_id, title, notes, summary, branch, status, wake_at, created_at, updated_at) VALUES (?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?, ?)`,
		task.ID, task.BotID, task.GroupID, task.Title, task.Notes, task.Summary, task.Branch, string(task.Status), optionalTime(task.WakeAt),
		formatTime(task.CreatedAt), formatTime(task.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create bot task: %w", err)
	}
	return nil
}

func (store *Store) BotTask(ctx context.Context, id string) (BotTask, error) {
	task, err := scanBotTask(store.database.QueryRowContext(ctx, `SELECT `+botTaskColumns+` FROM bot_tasks WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return BotTask{}, ErrNotFound
	}
	if err != nil {
		return BotTask{}, fmt.Errorf("read bot task %s: %w", id, err)
	}
	return task, nil
}

func (store *Store) UpdateBotTask(ctx context.Context, task BotTask) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE bot_tasks SET bot_id = NULLIF(?, ''), title = ?, notes = ?, summary = ?, branch = ?, status = ?, wake_at = ?, updated_at = ? WHERE id = ?`,
		task.BotID, task.Title, task.Notes, task.Summary, task.Branch, string(task.Status), optionalTime(task.WakeAt), formatTime(task.UpdatedAt), task.ID,
	)
	if err != nil {
		return fmt.Errorf("update bot task %s: %w", task.ID, err)
	}
	return requireChange(result)
}

func (store *Store) OpenBotTasks(ctx context.Context, botID string) ([]BotTask, error) {
	return store.queryBotTasks(ctx,
		`SELECT `+botTaskColumns+` FROM bot_tasks WHERE bot_id = ? AND status IN ('todo', 'working', 'review', 'blocked') ORDER BY created_at`,
		botID)
}

func (store *Store) BotTasks(ctx context.Context, botID string, limit int) ([]BotTask, error) {
	return store.queryBotTasks(ctx,
		`SELECT `+botTaskColumns+` FROM bot_tasks WHERE bot_id = ? ORDER BY updated_at DESC LIMIT ?`,
		botID, limit)
}

func (store *Store) GroupTasks(ctx context.Context, groupID string, limit int) ([]BotTask, error) {
	return store.queryBotTasks(ctx,
		`SELECT `+botTaskColumns+` FROM bot_tasks WHERE group_id = ? ORDER BY updated_at DESC LIMIT ?`,
		groupID, limit)
}

func (store *Store) OpenGroupTasks(ctx context.Context, groupID string) ([]BotTask, error) {
	return store.queryBotTasks(ctx,
		`SELECT `+botTaskColumns+` FROM bot_tasks WHERE group_id = ? AND status IN ('todo', 'working', 'review', 'blocked') ORDER BY created_at`,
		groupID)
}

func (store *Store) TakeGroupTask(ctx context.Context, taskID string, botID string, now time.Time) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE bot_tasks SET bot_id = ?, updated_at = ? WHERE id = ? AND group_id IS NOT NULL AND bot_id IS NULL`,
		botID, formatTime(now), taskID,
	)
	if err != nil {
		return fmt.Errorf("take group task %s: %w", taskID, err)
	}
	return requireChange(result)
}

func (store *Store) DueBotTasks(ctx context.Context, now time.Time) ([]BotTask, error) {
	return store.queryBotTasks(ctx,
		`SELECT `+botTaskColumns+` FROM bot_tasks WHERE status = 'blocked' AND wake_at != '' AND wake_at <= ? ORDER BY wake_at`,
		formatTime(now))
}

func (store *Store) queryBotTasks(ctx context.Context, query string, arguments ...any) ([]BotTask, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list bot tasks: %w", err)
	}
	defer rows.Close()
	tasks := []BotTask{}
	for rows.Next() {
		task, err := scanBotTask(rows)
		if err != nil {
			return nil, fmt.Errorf("read bot task row: %w", err)
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func scanBotTask(row rowScanner) (BotTask, error) {
	var task BotTask
	var status, wakeAt, createdAt, updatedAt string
	if err := row.Scan(&task.ID, &task.BotID, &task.GroupID, &task.Title, &task.Notes, &task.Summary, &task.Branch, &status, &wakeAt, &createdAt, &updatedAt); err != nil {
		return BotTask{}, err
	}
	task.Status = TaskStatus(status)
	if wakeAt != "" {
		task.WakeAt = parseTime(wakeAt)
	}
	task.CreatedAt = parseTime(createdAt)
	task.UpdatedAt = parseTime(updatedAt)
	return task, nil
}
