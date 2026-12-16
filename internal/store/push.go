package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type PushSubscription struct {
	Endpoint      string
	AuthSessionID string
	MemberID      string
	P256DH        string
	Auth          string
	CreatedAt     time.Time
}

func (store *Store) PushPrivateKey(ctx context.Context) ([]byte, error) {
	var privateKey []byte
	err := store.database.QueryRowContext(ctx, `SELECT private_key FROM push_keys WHERE id = 1`).Scan(&privateKey)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read push key: %w", err)
	}
	return privateKey, nil
}

func (store *Store) KeepPushPrivateKey(ctx context.Context, privateKey []byte, now time.Time) ([]byte, error) {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO push_keys (id, private_key, created_at) VALUES (1, ?, ?) ON CONFLICT (id) DO NOTHING`,
		privateKey, formatTime(now))
	if err != nil {
		return nil, fmt.Errorf("save push key: %w", err)
	}
	return store.PushPrivateKey(ctx)
}

func (store *Store) SavePushSubscription(ctx context.Context, subscription PushSubscription) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO push_subscriptions (endpoint, auth_session_id, member_id, p256dh, auth, created_at) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (endpoint) DO UPDATE SET auth_session_id = excluded.auth_session_id, member_id = excluded.member_id, p256dh = excluded.p256dh, auth = excluded.auth`,
		subscription.Endpoint, subscription.AuthSessionID, subscription.MemberID, subscription.P256DH, subscription.Auth, formatTime(subscription.CreatedAt))
	if err != nil {
		return fmt.Errorf("save push subscription: %w", err)
	}
	return nil
}

func (store *Store) DeletePushSubscription(ctx context.Context, endpoint string) error {
	if _, err := store.database.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE endpoint = ?`, endpoint); err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}
	return nil
}

func (store *Store) DeleteMemberPushSubscription(ctx context.Context, memberID string, endpoint string) error {
	_, err := store.database.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE member_id = ? AND endpoint = ?`, memberID, endpoint)
	if err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}
	return nil
}

func (store *Store) PushSubscriptionsOf(ctx context.Context, memberID string) ([]PushSubscription, error) {
	rows, err := store.database.QueryContext(ctx,
		`SELECT push_subscriptions.endpoint, push_subscriptions.auth_session_id, push_subscriptions.member_id, push_subscriptions.p256dh, push_subscriptions.auth, push_subscriptions.created_at
		FROM push_subscriptions JOIN members ON members.id = push_subscriptions.member_id
		WHERE push_subscriptions.member_id = ? AND members.removed_at = ''`, memberID)
	if err != nil {
		return nil, fmt.Errorf("list push subscriptions of %s: %w", memberID, err)
	}
	defer rows.Close()
	subscriptions := []PushSubscription{}
	for rows.Next() {
		var subscription PushSubscription
		var createdAt string
		if err := rows.Scan(&subscription.Endpoint, &subscription.AuthSessionID, &subscription.MemberID, &subscription.P256DH, &subscription.Auth, &createdAt); err != nil {
			return nil, fmt.Errorf("read push subscription: %w", err)
		}
		subscription.CreatedAt = parseTime(createdAt)
		subscriptions = append(subscriptions, subscription)
	}
	return subscriptions, rows.Err()
}
