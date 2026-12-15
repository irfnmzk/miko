package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type BotReview struct {
	BotID         string
	PendingTurns  int
	ReviewedUntil time.Time
}

func (store *Store) BotReview(ctx context.Context, botID string) (BotReview, error) {
	review := BotReview{BotID: botID}
	var reviewedUntil string
	err := store.database.QueryRowContext(ctx,
		`SELECT pending_turns, reviewed_until FROM bot_reviews WHERE bot_id = ?`, botID,
	).Scan(&review.PendingTurns, &reviewedUntil)
	if errors.Is(err, sql.ErrNoRows) {
		return review, nil
	}
	if err != nil {
		return BotReview{}, fmt.Errorf("read bot review %s: %w", botID, err)
	}
	review.ReviewedUntil = optionalParsedTime(reviewedUntil)
	return review, nil
}

func (store *Store) CountReviewTurn(ctx context.Context, botID string) (int, error) {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO bot_reviews (bot_id, pending_turns) VALUES (?, 1)
		 ON CONFLICT (bot_id) DO UPDATE SET pending_turns = pending_turns + 1`, botID)
	if err != nil {
		return 0, fmt.Errorf("count review turn: %w", err)
	}
	review, err := store.BotReview(ctx, botID)
	return review.PendingTurns, err
}

func (store *Store) MarkReviewed(ctx context.Context, botID string, until time.Time) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO bot_reviews (bot_id, pending_turns, reviewed_until) VALUES (?, 0, ?)
		 ON CONFLICT (bot_id) DO UPDATE SET pending_turns = 0, reviewed_until = excluded.reviewed_until`,
		botID, formatTime(until))
	if err != nil {
		return fmt.Errorf("mark reviewed: %w", err)
	}
	return nil
}

func optionalParsedTime(text string) time.Time {
	if text == "" {
		return time.Time{}
	}
	return parseTime(text)
}
