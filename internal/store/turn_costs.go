package store

import (
	"context"
	"fmt"
	"time"
)

type TurnCost struct {
	SessionID string
	BotID     string
	GroupID   string
	MemberID  string
	Credits   float64
	CreatedAt time.Time
}

type NamedCredits struct {
	ID      string
	Name    string
	Credits float64
}

func (store *Store) AddTurnCost(ctx context.Context, cost TurnCost) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO turn_costs (session_id, bot_id, group_id, member_id, credits, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		cost.SessionID, cost.BotID, cost.GroupID, cost.MemberID, cost.Credits, formatTime(cost.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("save turn cost: %w", err)
	}
	return nil
}

func (store *Store) CreditsByBot(ctx context.Context, memberID string, since time.Time) ([]NamedCredits, error) {
	return store.namedCredits(ctx,
		`SELECT turn_costs.bot_id, COALESCE(bots.name, ''), SUM(turn_costs.credits) FROM turn_costs
		 LEFT JOIN bots ON bots.id = turn_costs.bot_id
		 WHERE turn_costs.bot_id != '' AND turn_costs.member_id = ? AND turn_costs.created_at >= ?
		 GROUP BY turn_costs.bot_id ORDER BY SUM(turn_costs.credits) DESC`, memberID, since)
}

func (store *Store) CreditsByGroup(ctx context.Context, memberID string, since time.Time) ([]NamedCredits, error) {
	return store.namedCredits(ctx,
		`SELECT turn_costs.group_id, COALESCE(groups.name, ''), SUM(turn_costs.credits) FROM turn_costs
		 LEFT JOIN groups ON groups.id = turn_costs.group_id
		 WHERE turn_costs.group_id != '' AND turn_costs.member_id = ? AND turn_costs.created_at >= ?
		 GROUP BY turn_costs.group_id ORDER BY SUM(turn_costs.credits) DESC`, memberID, since)
}

func (store *Store) CreditsByMember(ctx context.Context, since time.Time) ([]NamedCredits, error) {
	return store.namedCredits(ctx,
		`SELECT turn_costs.member_id, COALESCE(members.name, ''), SUM(turn_costs.credits) FROM turn_costs
		 LEFT JOIN members ON members.id = turn_costs.member_id
		 WHERE turn_costs.member_id != '' AND turn_costs.created_at >= ?
		 GROUP BY turn_costs.member_id ORDER BY SUM(turn_costs.credits) DESC`, since)
}

func (store *Store) namedCredits(ctx context.Context, query string, arguments ...any) ([]NamedCredits, error) {
	for index, argument := range arguments {
		if moment, isTime := argument.(time.Time); isTime {
			arguments[index] = formatTime(moment)
		}
	}
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("sum credits: %w", err)
	}
	defer rows.Close()
	totals := []NamedCredits{}
	for rows.Next() {
		var total NamedCredits
		if err := rows.Scan(&total.ID, &total.Name, &total.Credits); err != nil {
			return nil, fmt.Errorf("read credits row: %w", err)
		}
		totals = append(totals, total)
	}
	return totals, rows.Err()
}

func (store *Store) FirstTurnCost(ctx context.Context) (time.Time, bool, error) {
	var first string
	err := store.database.QueryRowContext(ctx, `SELECT COALESCE(MIN(created_at), '') FROM turn_costs`).Scan(&first)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("read first turn cost: %w", err)
	}
	if first == "" {
		return time.Time{}, false, nil
	}
	return parseTime(first), true, nil
}
