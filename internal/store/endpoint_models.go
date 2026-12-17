package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type EndpointModel struct {
	EndpointID      string
	ModelID         string
	Name            string
	Vendor          string
	ContextLength   int
	InputPrice      float64
	OutputPrice     float64
	CacheReadPrice  float64
	ReasoningLevels []string
	ReasoningToggle bool
	Interleaved     string
	Vision          string
	Tools           bool
	Images          bool
	Pinned          bool
	Logo            string
}

const endpointModelSelect = `endpoint_id, model_id, name, vendor, context_length, input_price, output_price, tools,
	CASE vision WHEN 'yes' THEN 1 WHEN 'no' THEN 0 ELSE images END, pinned, logo, cache_read_price, reasoning_levels, reasoning_toggle, interleaved, vision`

const endpointModelColumns = `endpoint_id, model_id, name, vendor, context_length, input_price, output_price, tools, images, pinned, logo, cache_read_price, reasoning_levels, reasoning_toggle, interleaved`

func (store *Store) EndpointModels(ctx context.Context, endpointID string) ([]EndpointModel, error) {
	return store.queryEndpointModels(ctx,
		`SELECT `+endpointModelSelect+` FROM endpoint_models WHERE endpoint_id = ? ORDER BY name`, endpointID)
}

func (store *Store) PinnedEndpointModels(ctx context.Context) ([]EndpointModel, error) {
	return store.queryEndpointModels(ctx,
		`SELECT `+endpointModelSelect+` FROM endpoint_models WHERE pinned = 1 AND tools = 1 ORDER BY endpoint_id, name`)
}

func (store *Store) EndpointModel(ctx context.Context, endpointID string, modelID string) (EndpointModel, bool, error) {
	models, err := store.queryEndpointModels(ctx,
		`SELECT `+endpointModelSelect+` FROM endpoint_models WHERE endpoint_id = ? AND model_id = ?`, endpointID, modelID)
	if err != nil || len(models) == 0 {
		return EndpointModel{}, false, err
	}
	return models[0], true, nil
}

func (store *Store) ReplaceEndpointModels(ctx context.Context, endpointID string, models []EndpointModel) error {
	transaction, err := store.database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin replacing endpoint models: %w", err)
	}
	defer transaction.Rollback()
	pinned, err := pinnedModelIDs(ctx, transaction, endpointID)
	if err != nil {
		return err
	}
	visions, err := visionChoices(ctx, transaction, endpointID)
	if err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, `DELETE FROM endpoint_models WHERE endpoint_id = ?`, endpointID); err != nil {
		return fmt.Errorf("clear endpoint models: %w", err)
	}
	for _, model := range models {
		_, err := transaction.ExecContext(ctx,
			`INSERT INTO endpoint_models (`+endpointModelColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			endpointID, model.ModelID, model.Name, model.Vendor, model.ContextLength, model.InputPrice, model.OutputPrice,
			model.Tools, model.Images, pinned[model.ModelID] || model.Pinned, model.Logo, model.CacheReadPrice,
			strings.Join(model.ReasoningLevels, ","), model.ReasoningToggle, model.Interleaved,
		)
		if err != nil {
			return fmt.Errorf("save endpoint model %s: %w", model.ModelID, err)
		}
		if vision := visions[model.ModelID]; vision != "" {
			if _, err := transaction.ExecContext(ctx,
				`UPDATE endpoint_models SET vision = ? WHERE endpoint_id = ? AND model_id = ?`, vision, endpointID, model.ModelID); err != nil {
				return fmt.Errorf("keep vision of %s: %w", model.ModelID, err)
			}
		}
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit endpoint models: %w", err)
	}
	return nil
}

func pinnedModelIDs(ctx context.Context, transaction *sql.Tx, endpointID string) (map[string]bool, error) {
	rows, err := transaction.QueryContext(ctx,
		`SELECT model_id FROM endpoint_models WHERE endpoint_id = ? AND pinned = 1`, endpointID)
	if err != nil {
		return nil, fmt.Errorf("list pinned models: %w", err)
	}
	defer rows.Close()
	pinned := map[string]bool{}
	for rows.Next() {
		var modelID string
		if err := rows.Scan(&modelID); err != nil {
			return nil, fmt.Errorf("read pinned model row: %w", err)
		}
		pinned[modelID] = true
	}
	return pinned, rows.Err()
}

func visionChoices(ctx context.Context, transaction *sql.Tx, endpointID string) (map[string]string, error) {
	rows, err := transaction.QueryContext(ctx,
		`SELECT model_id, vision FROM endpoint_models WHERE endpoint_id = ? AND vision != ''`, endpointID)
	if err != nil {
		return nil, fmt.Errorf("list vision choices: %w", err)
	}
	defer rows.Close()
	choices := map[string]string{}
	for rows.Next() {
		var modelID, vision string
		if err := rows.Scan(&modelID, &vision); err != nil {
			return nil, fmt.Errorf("read vision choice: %w", err)
		}
		choices[modelID] = vision
	}
	return choices, rows.Err()
}

func (store *Store) SetEndpointModelVision(ctx context.Context, endpointID string, modelID string, sees bool) error {
	vision := "no"
	if sees {
		vision = "yes"
	}
	result, err := store.database.ExecContext(ctx,
		`UPDATE endpoint_models SET vision = ? WHERE endpoint_id = ? AND model_id = ?`, vision, endpointID, modelID)
	if err != nil {
		return fmt.Errorf("set vision of endpoint model %s: %w", modelID, err)
	}
	return requireChange(result)
}

func (store *Store) SetEndpointModelPinned(ctx context.Context, endpointID string, modelID string, pinned bool) error {
	result, err := store.database.ExecContext(ctx,
		`UPDATE endpoint_models SET pinned = ? WHERE endpoint_id = ? AND model_id = ?`, pinned, endpointID, modelID)
	if err != nil {
		return fmt.Errorf("pin endpoint model %s: %w", modelID, err)
	}
	return requireChange(result)
}

func (store *Store) queryEndpointModels(ctx context.Context, query string, arguments ...any) ([]EndpointModel, error) {
	rows, err := store.database.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("list endpoint models: %w", err)
	}
	defer rows.Close()
	models := []EndpointModel{}
	for rows.Next() {
		var model EndpointModel
		var levels string
		err := rows.Scan(&model.EndpointID, &model.ModelID, &model.Name, &model.Vendor, &model.ContextLength,
			&model.InputPrice, &model.OutputPrice, &model.Tools, &model.Images, &model.Pinned, &model.Logo, &model.CacheReadPrice,
			&levels, &model.ReasoningToggle, &model.Interleaved, &model.Vision)
		if err != nil {
			return nil, fmt.Errorf("read endpoint model row: %w", err)
		}
		model.ReasoningLevels = splitLevels(levels)
		models = append(models, model)
	}
	return models, rows.Err()
}

func splitLevels(joined string) []string {
	if joined == "" {
		return nil
	}
	return strings.Split(joined, ",")
}
