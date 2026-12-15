package store

import (
	"context"
	"fmt"
)

type ConnectionTool struct {
	ConnectionID    string
	Name            string
	Title           string
	Description     string
	InputSchema     string
	DescriptionHash string
	WriteLooking    bool
	Rule            string
	Changed         bool
}

const connectionToolColumns = `connection_id, name, title, description, input_schema, description_hash, write_looking, rule, changed`

func (store *Store) ConnectionTools(ctx context.Context, connectionID string) ([]ConnectionTool, error) {
	return store.queryConnectionTools(ctx,
		`SELECT `+connectionToolColumns+` FROM connection_tools WHERE connection_id = ? ORDER BY name`, connectionID)
}

func (store *Store) BotConnectionTools(ctx context.Context, botID string) ([]ConnectionTool, error) {
	return store.queryConnectionTools(ctx,
		`SELECT connection_tools.connection_id, connection_tools.name, connection_tools.title, connection_tools.description,
		 connection_tools.input_schema, connection_tools.description_hash, connection_tools.write_looking,
		 connection_tools.rule, connection_tools.changed
		 FROM connection_tools JOIN bot_connections ON bot_connections.connection_id = connection_tools.connection_id
		 WHERE bot_connections.bot_id = ? ORDER BY connection_tools.connection_id, connection_tools.name`, botID)
}

func (store *Store) ReplaceConnectionTools(ctx context.Context, connectionID string, tools []ConnectionTool) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin replace connection tools: %w", err)
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(ctx, `DELETE FROM connection_tools WHERE connection_id = ?`, connectionID); err != nil {
		return fmt.Errorf("clear connection tools: %w", err)
	}
	for _, tool := range tools {
		_, err := transaction.ExecContext(ctx,
			`INSERT INTO connection_tools (`+connectionToolColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			connectionID, tool.Name, tool.Title, tool.Description, tool.InputSchema, tool.DescriptionHash,
			tool.WriteLooking, tool.Rule, tool.Changed,
		)
		if err != nil {
			return fmt.Errorf("save connection tool %s: %w", tool.Name, err)
		}
	}
	return transaction.Commit()
}

func (store *Store) SetConnectionToolRule(ctx context.Context, connectionID string, name string, rule string) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE connection_tools SET rule = ?, changed = 0 WHERE connection_id = ? AND name = ?`, rule, connectionID, name)
	if err != nil {
		return fmt.Errorf("set rule of tool %s: %w", name, err)
	}
	return requireChange(result)
}

func (store *Store) queryConnectionTools(ctx context.Context, query string, arguments ...any) ([]ConnectionTool, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list connection tools: %w", err)
	}
	defer rows.Close()
	tools := []ConnectionTool{}
	for rows.Next() {
		var tool ConnectionTool
		err := rows.Scan(&tool.ConnectionID, &tool.Name, &tool.Title, &tool.Description, &tool.InputSchema,
			&tool.DescriptionHash, &tool.WriteLooking, &tool.Rule, &tool.Changed)
		if err != nil {
			return nil, fmt.Errorf("read connection tool row: %w", err)
		}
		tools = append(tools, tool)
	}
	return tools, rows.Err()
}
