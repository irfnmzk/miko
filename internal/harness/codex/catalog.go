package codex

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	catalogLifetime     = 30 * time.Minute
	catalogRetry        = time.Minute
	effortLabel         = "Effort"
	notSignedInTemplate = "Sign in to Codex: run %s."
	notInstalledFormat  = "Install Codex: %s"
	maxModelPages       = 10
)

type catalogCache struct {
	mutex   sync.Mutex
	catalog *harness.Catalog
	readAt  time.Time
}

func (codex *Codex) Catalog(ctx context.Context) harness.Catalog {
	codex.catalog.mutex.Lock()
	defer codex.catalog.mutex.Unlock()
	if cached := codex.catalog.catalog; cached != nil && codex.options.Now().Sub(codex.catalog.readAt) < catalogAge(*cached) {
		return *cached
	}
	read := codex.readCatalog(ctx)
	codex.catalog.catalog = &read
	codex.catalog.readAt = codex.options.Now()
	return read
}

func catalogAge(catalog harness.Catalog) time.Duration {
	if catalog.Available {
		return catalogLifetime
	}
	return catalogRetry
}

func (codex *Codex) readCatalog(ctx context.Context) harness.Catalog {
	catalog := harness.Catalog{ID: harnessID, Name: harnessName, Models: []harness.Model{}, SlashCommands: []harness.SlashCommand{}}
	readiness := codex.Readiness(ctx)
	if !readiness.Installed {
		catalog.Problem = fmt.Sprintf(notInstalledFormat, readiness.InstallCommand)
		return catalog
	}
	if !readiness.SignedIn {
		catalog.Problem = fmt.Sprintf(notSignedInTemplate, readiness.SignInCommand)
		return catalog
	}
	listed, err := codex.listModels(ctx)
	if err != nil {
		catalog.Problem = err.Error()
		return catalog
	}
	catalog.Models = modelsOf(listed)
	catalog.SlashCommands = []harness.SlashCommand{{Name: compactCommand, Description: "Summarize the conversation to free up context"}}
	catalog.Available = len(catalog.Models) > 0
	if !catalog.Available {
		catalog.Problem = "Codex lists no models."
	}
	return catalog
}

func (codex *Codex) listModels(ctx context.Context) ([]listedModel, error) {
	server, err := codex.runningServer(ctx)
	if err != nil {
		return nil, err
	}
	listCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	listed := []listedModel{}
	cursor := ""
	for page := 0; page < maxModelPages; page++ {
		var result modelListResult
		if err := server.call(listCtx, methodModelList, modelListParams{Cursor: cursor}, &result); err != nil {
			return nil, err
		}
		listed = append(listed, result.Data...)
		if result.NextCursor == "" {
			break
		}
		cursor = result.NextCursor
	}
	return listed, nil
}

func modelsOf(listed []listedModel) []harness.Model {
	models := []harness.Model{}
	for _, model := range listed {
		if model.Hidden {
			continue
		}
		models = append(models, harness.Model{
			ID:        model.ID,
			Name:      model.DisplayName,
			IsDefault: model.IsDefault,
			Images:    acceptsImages(model.InputModalities),
			Options:   effortOptions(model),
		})
	}
	return models
}

func acceptsImages(modalities []string) bool {
	for _, modality := range modalities {
		if modality == inputTypeImage {
			return true
		}
	}
	return false
}

func effortOptions(model listedModel) []harness.Option {
	if len(model.SupportedReasoningEfforts) == 0 {
		return nil
	}
	choices := []harness.Choice{}
	for _, effort := range model.SupportedReasoningEfforts {
		choices = append(choices, harness.Choice{
			ID:          effort.ReasoningEffort,
			Label:       effortName(effort.ReasoningEffort),
			Description: effort.Description,
			IsDefault:   effort.ReasoningEffort == model.DefaultReasoningEffort,
		})
	}
	return []harness.Option{{ID: effortOptionID, Label: effortLabel, Choices: choices}}
}

func effortName(level string) string {
	if level == "xhigh" {
		return "Extra high"
	}
	if level == "" {
		return level
	}
	return strings.ToUpper(level[:1]) + level[1:]
}
