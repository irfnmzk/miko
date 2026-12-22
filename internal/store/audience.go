package store

import (
	"context"
	"fmt"
)

func (store *Store) SessionAudience(ctx context.Context, sessionID string) ([]string, error) {
	return store.memberIDs(ctx,
		`SELECT bots.owner_id FROM sessions JOIN bots ON bots.id = sessions.bot_id WHERE sessions.id = ?
		 UNION
		 SELECT bot_shares.member_id FROM bot_shares JOIN sessions ON sessions.bot_id = bot_shares.bot_id
		 WHERE sessions.id = ? AND bot_shares.member_id != ? AND (
			 sessions.id = (SELECT session_id FROM bots WHERE id = sessions.bot_id)
			 OR EXISTS (SELECT 1 FROM threads WHERE threads.session_id = sessions.id)
		 )
		 UNION
		 SELECT members.id FROM members JOIN bot_shares ON bot_shares.member_id = ?
		 JOIN sessions ON sessions.bot_id = bot_shares.bot_id
		 WHERE sessions.id = ? AND members.removed_at = '' AND (
			 sessions.id = (SELECT session_id FROM bots WHERE id = sessions.bot_id)
			 OR EXISTS (SELECT 1 FROM threads WHERE threads.session_id = sessions.id)
		 )`,
		sessionID, sessionID, ShareEveryone, ShareEveryone, sessionID)
}

func (store *Store) BotOwnerAudience(ctx context.Context, botID string) ([]string, error) {
	return store.memberIDs(ctx, `SELECT owner_id FROM bots WHERE id = ?`, botID)
}

func (store *Store) BotAudience(ctx context.Context, botID string) ([]string, error) {
	return store.memberIDs(ctx,
		`SELECT owner_id FROM bots WHERE id = ?
		 UNION
		 SELECT member_id FROM bot_shares WHERE bot_id = ? AND member_id != ?
		 UNION
		 SELECT members.id FROM members JOIN bot_shares ON bot_shares.member_id = ?
		 WHERE bot_shares.bot_id = ? AND members.removed_at = ''`,
		botID, botID, ShareEveryone, ShareEveryone, botID)
}

func (store *Store) memberIDs(ctx context.Context, query string, arguments ...any) ([]string, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list audience: %w", err)
	}
	defer rows.Close()
	memberIDs := []string{}
	for rows.Next() {
		var memberID string
		if err := rows.Scan(&memberID); err != nil {
			return nil, fmt.Errorf("read audience row: %w", err)
		}
		if memberID != "" {
			memberIDs = append(memberIDs, memberID)
		}
	}
	return memberIDs, rows.Err()
}
