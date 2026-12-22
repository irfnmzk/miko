package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/hostcli"
)

const (
	catalogLifetime     = 30 * time.Minute
	catalogRetry        = time.Minute
	defaultModelValue   = "default"
	defaultEffort       = "high"
	effortLabel         = "Effort"
	probeTimeout        = 30 * time.Second
	probeFolderName     = "probe"
	notSignedInTemplate = "Sign in to Claude Code: run %s."
	notInstalledFormat  = "Install Claude Code: %s"
)

type catalogCache struct {
	mutex   sync.Mutex
	catalog *harness.Catalog
	readAt  time.Time
}

type initializeAnswer struct {
	Commands []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	} `json:"commands"`
	Models  []cliModel `json:"models"`
	Account struct {
		Email            string `json:"email"`
		SubscriptionType string `json:"subscriptionType"`
	} `json:"account"`
}

type cliModel struct {
	Value                 string   `json:"value"`
	ResolvedModel         string   `json:"resolvedModel"`
	DisplayName           string   `json:"displayName"`
	Description           string   `json:"description"`
	Overflow              bool     `json:"overflow"`
	SupportsEffort        bool     `json:"supportsEffort"`
	SupportedEffortLevels []string `json:"supportedEffortLevels"`
}

func (claude *Claude) Catalog(ctx context.Context) harness.Catalog {
	claude.catalog.mutex.Lock()
	defer claude.catalog.mutex.Unlock()
	if cached := claude.catalog.catalog; cached != nil && claude.options.Now().Sub(claude.catalog.readAt) < claude.catalogAge(*cached) {
		return *cached
	}
	read := claude.readCatalog(ctx)
	claude.catalog.catalog = &read
	claude.catalog.readAt = claude.options.Now()
	return read
}

func (claude *Claude) catalogAge(catalog harness.Catalog) time.Duration {
	if catalog.Available {
		return catalogLifetime
	}
	return catalogRetry
}

func (claude *Claude) readCatalog(ctx context.Context) harness.Catalog {
	catalog := harness.Catalog{ID: harnessID, Name: harnessName, Models: []harness.Model{}, SlashCommands: []harness.SlashCommand{}}
	readiness := claude.Readiness(ctx)
	if !readiness.Installed {
		catalog.Problem = fmt.Sprintf(notInstalledFormat, readiness.InstallCommand)
		return catalog
	}
	if !readiness.SignedIn {
		catalog.Problem = fmt.Sprintf(notSignedInTemplate, readiness.SignInCommand)
		return catalog
	}
	answer, err := claude.probe(ctx)
	if err != nil {
		catalog.Problem = err.Error()
		return catalog
	}
	catalog.Models = modelsOf(answer.Models)
	catalog.SlashCommands = commandsOf(answer)
	catalog.Available = len(catalog.Models) > 0
	if !catalog.Available {
		catalog.Problem = "Claude Code lists no models."
	}
	return catalog
}

func modelsOf(listed []cliModel) []harness.Model {
	defaultModel := ""
	for _, model := range listed {
		if model.Value == defaultModelValue {
			defaultModel = model.ResolvedModel
		}
	}
	models := []harness.Model{}
	for _, model := range listed {
		if model.Value == defaultModelValue || model.Overflow {
			continue
		}
		models = append(models, harness.Model{
			ID:        model.Value,
			Name:      model.DisplayName,
			IsDefault: model.ResolvedModel == defaultModel,
			Images:    true,
			Options:   effortOptions(model),
		})
	}
	return models
}

func effortOptions(model cliModel) []harness.Option {
	if !model.SupportsEffort || len(model.SupportedEffortLevels) == 0 {
		return nil
	}
	choices := []harness.Choice{}
	for _, level := range model.SupportedEffortLevels {
		choices = append(choices, harness.Choice{ID: level, Label: effortName(level), IsDefault: level == defaultEffort})
	}
	return []harness.Option{{ID: effortOptionID, Label: effortLabel, Choices: choices}}
}

func effortName(level string) string {
	switch level {
	case "xhigh":
		return "Extra high"
	case "max":
		return "Max"
	}
	if level == "" {
		return level
	}
	return strings.ToUpper(level[:1]) + level[1:]
}

func commandsOf(answer initializeAnswer) []harness.SlashCommand {
	for _, command := range answer.Commands {
		if command.Name == compactCommand {
			return []harness.SlashCommand{{Name: command.Name, Description: command.Description}}
		}
	}
	return []harness.SlashCommand{}
}

func (claude *Claude) probe(ctx context.Context) (initializeAnswer, error) {
	command, _ := claude.command()
	folder := filepath.Join(claude.options.Home, probeFolderName)
	if err := hostcli.EnsureFolder(folder); err != nil {
		return initializeAnswer{}, err
	}
	process, err := startProcess(launch{
		command:     command,
		arguments:   probeArguments(),
		directory:   folder,
		environment: claude.environment(),
		logs:        claude.options.Logs,
		deliver:     func(streamMessage) {},
	})
	if err != nil {
		return initializeAnswer{}, err
	}
	defer process.stop(context.Background())
	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	response, err := process.control(probeCtx, map[string]any{"subtype": controlInitialize, "hooks": nil})
	if err != nil {
		return initializeAnswer{}, fmt.Errorf("ask claude for its models: %w", err)
	}
	var answer initializeAnswer
	if err := json.Unmarshal(response.Response, &answer); err != nil {
		return initializeAnswer{}, fmt.Errorf("read claude's models: %w", err)
	}
	return answer, nil
}

func probeArguments() []string {
	return []string{
		"-p",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--verbose",
		"--setting-sources", "",
		"--strict-mcp-config",
		"--tools", "",
		"--no-session-persistence",
	}
}
