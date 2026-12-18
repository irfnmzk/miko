package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

func (store *Store) ThreadReviewedAt(ctx context.Context, threadID string) (time.Time, error) {
	var reviewedAt string
	err := store.database.QueryRowContext(ctx, `SELECT reviewed_at FROM threads WHERE id = ?`, threadID).Scan(&reviewedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, ErrNotFound
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("read review time of thread %s: %w", threadID, err)
	}
	return parseTime(reviewedAt), nil
}

func (store *Store) MarkThreadReviewed(ctx context.Context, threadID string, at time.Time) error {
	result, err := store.database.ExecContext(ctx, `UPDATE threads SET reviewed_at = ? WHERE id = ?`, formatTime(at), threadID)
	if err != nil {
		return fmt.Errorf("mark thread %s reviewed: %w", threadID, err)
	}
	return requireChange(result)
}
