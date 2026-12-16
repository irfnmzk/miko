package store

import (
	"context"
	"fmt"
)

func (store *Store) SessionAudience(ctx context.Context, sessionID string) ([]string, error) {
	return store.memberIDs(ctx,
		`SELECT bots.owner_id FROM sessions JOIN bots ON bots.id = sessions.bot_id WHERE sessions.id = ?
		 UNION
		 SELECT group_people.member_id FROM group_people JOIN groups ON groups.id = group_people.group_id WHERE groups.session_id = ?`,
		sessionID, sessionID)
}

func (store *Store) BotAudience(ctx context.Context, botID string) ([]string, error) {
	return store.memberIDs(ctx,
		`SELECT owner_id FROM bots WHERE id = ?
		 UNION
		 SELECT group_people.member_id FROM group_people JOIN group_members ON group_members.group_id = group_people.group_id
		 WHERE group_members.bot_id = ?`,
		botID, botID)
}

func (store *Store) GroupAudience(ctx context.Context, groupID string) ([]string, error) {
	return store.memberIDs(ctx, `SELECT member_id FROM group_people WHERE group_id = ?`, groupID)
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
