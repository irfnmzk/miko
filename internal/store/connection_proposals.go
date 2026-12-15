package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type ConnectionProposal struct {
	ID           string
	BotID        string
	ItemID       string
	Kind         string
	URL          string
	ConnectionID string
	Title        string
	Icon         string
	AuthKind     string
	Reason       string
	FoundAt      string
	State        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

const connectionProposalColumns = `id, bot_id, item_id, kind, url, connection_id, title, icon, auth_kind, reason, found_at, state, created_at, updated_at`

func (store *Store) CreateConnectionProposal(ctx context.Context, proposal ConnectionProposal) error {
	_, err := store.database.ExecContext(ctx,
		`INSERT INTO connection_proposals (`+connectionProposalColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		proposal.ID, proposal.BotID, proposal.ItemID, proposal.Kind, proposal.URL, proposal.ConnectionID, proposal.Title,
		proposal.Icon, proposal.AuthKind, proposal.Reason, proposal.FoundAt, proposal.State,
		formatTime(proposal.CreatedAt), formatTime(proposal.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf("create connection proposal: %w", err)
	}
	return nil
}

func (store *Store) UpdateConnectionProposal(ctx context.Context, proposal ConnectionProposal) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE connection_proposals SET item_id = ?, connection_id = ?, state = ?, updated_at = ? WHERE id = ?`,
		proposal.ItemID, proposal.ConnectionID, proposal.State, formatTime(proposal.UpdatedAt), proposal.ID,
	)
	if err != nil {
		return fmt.Errorf("update connection proposal %s: %w", proposal.ID, err)
	}
	return requireChange(result)
}

func (store *Store) ConnectionProposal(ctx context.Context, id string) (ConnectionProposal, error) {
	proposal, err := scanConnectionProposal(store.database.QueryRowContext(ctx,
		`SELECT `+connectionProposalColumns+` FROM connection_proposals WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return ConnectionProposal{}, ErrNotFound
	}
	if err != nil {
		return ConnectionProposal{}, fmt.Errorf("read connection proposal %s: %w", id, err)
	}
	return proposal, nil
}

func (store *Store) ConnectionProposalOfItem(ctx context.Context, itemID string) (ConnectionProposal, error) {
	proposal, err := scanConnectionProposal(store.database.QueryRowContext(ctx,
		`SELECT `+connectionProposalColumns+` FROM connection_proposals WHERE item_id = ?`, itemID))
	if errors.Is(err, sql.ErrNoRows) {
		return ConnectionProposal{}, ErrNotFound
	}
	if err != nil {
		return ConnectionProposal{}, fmt.Errorf("read connection proposal of item %s: %w", itemID, err)
	}
	return proposal, nil
}

func (store *Store) OpenConnectionProposal(ctx context.Context, botID string, url string) (ConnectionProposal, error) {
	proposal, err := scanConnectionProposal(store.database.QueryRowContext(ctx,
		`SELECT `+connectionProposalColumns+` FROM connection_proposals WHERE bot_id = ? AND url = ? AND state = 'pending'`, botID, url))
	if errors.Is(err, sql.ErrNoRows) {
		return ConnectionProposal{}, ErrNotFound
	}
	if err != nil {
		return ConnectionProposal{}, fmt.Errorf("read open connection proposal: %w", err)
	}
	return proposal, nil
}

func scanConnectionProposal(row rowScanner) (ConnectionProposal, error) {
	var proposal ConnectionProposal
	var createdAt, updatedAt string
	err := row.Scan(&proposal.ID, &proposal.BotID, &proposal.ItemID, &proposal.Kind, &proposal.URL, &proposal.ConnectionID,
		&proposal.Title, &proposal.Icon, &proposal.AuthKind, &proposal.Reason, &proposal.FoundAt, &proposal.State,
		&createdAt, &updatedAt)
	if err != nil {
		return ConnectionProposal{}, err
	}
	proposal.CreatedAt = parseTime(createdAt)
	proposal.UpdatedAt = parseTime(updatedAt)
	return proposal, nil
}
