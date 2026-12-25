package kiro

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
)

const (
	harnessID       = "kiro"
	harnessName     = "Kiro"
	catalogLifetime = 10 * time.Minute
	listTimeout     = 30 * time.Second
	compactMethod   = "_kiro/session/compact"
	templateMethod  = "_kiro/config/template"
)

var (
	claudeEffort    = []string{"low", "medium", "high", "xhigh", "max"}
	claudeOldEffort = []string{"low", "medium", "high", "max"}
	gptEffort       = []string{"none", "low", "medium", "high", "xhigh", "max"}
	kimiEffort      = []string{"low", "high", "max"}
)

type effortLevels struct {
	levels       []string
	defaultLevel string
}

var modelEffort = map[string]effortLevels{
	"claude-fable-5.1":  {claudeEffort, "high"},
	"claude-opus-5.5":   {claudeEffort, "medium"},
	"claude-opus-5":     {claudeEffort, "high"},
	"claude-opus-4.8":   {claudeEffort, "high"},
	"claude-opus-4.7":   {claudeEffort, "xhigh"},
	"claude-opus-4.6":   {claudeOldEffort, "high"},
	"claude-sonnet-5.5": {claudeEffort, "high"},
	"claude-sonnet-5":   {claudeEffort, "high"},
	"claude-sonnet-4.6": {claudeOldEffort, "high"},
	"gpt-5.6-sol":       {gptEffort, "high"},
	"gpt-5.6-terra":     {gptEffort, "high"},
	"gpt-5.6-luna":      {gptEffort, "high"},
	"kimi-k3":           {kimiEffort, "max"},
}

var effortLabels = map[string]string{
	"none": "None", "low": "Low", "medium": "Medium", "high": "High", "xhigh": "Extra High", "max": "Max",
}

type modelList struct {
	Models []struct {
		ModelID        string  `json:"model_id"`
		ModelName      string  `json:"model_name"`
		RateMultiplier float64 `json:"rate_multiplier"`
	} `json:"models"`
	DefaultModel string `json:"default_model"`
}

type configTemplate struct {
	ConfigOptions []acp.ConfigOption `json:"configOptions"`
}

func (kiro *Kiro) ID() string {
	return harnessID
}

func (kiro *Kiro) Catalog(ctx context.Context) harness.Catalog {
	if kiro.options.CatalogFrom != nil {
		return kiro.options.CatalogFrom(ctx)
	}
	kiro.catalogMutex.Lock()
	defer kiro.catalogMutex.Unlock()
	if kiro.catalog != nil && time.Since(kiro.catalogAt) < catalogLifetime {
		return *kiro.catalog
	}
	catalog := kiro.loadCatalog(ctx)
	if !catalog.Available {
		return catalog
	}
	kiro.catalog = &catalog
	kiro.catalogAt = time.Now()
	return catalog
}

func (kiro *Kiro) defaultModel(ctx context.Context) string {
	for _, model := range kiro.Catalog(ctx).Models {
		if model.ID == defaultModelID {
			return model.Alias
		}
	}
	return fallbackModel
}

func (kiro *Kiro) loadCatalog(ctx context.Context) harness.Catalog {
	catalog := harness.Catalog{
		ID:            harnessID,
		Name:          harnessName,
		Available:     true,
		SlashCommands: []harness.SlashCommand{{Name: "compact", Description: "Summarize the conversation to free up context"}},
	}
	defer kiro.check()()
	wasRunning := kiro.isRunning()
	list, err := kiro.listModels(ctx)
	if err != nil {
		catalog.Available = false
		catalog.Problem = err.Error()
	}
	agents := kiro.agentOption(ctx)
	if !wasRunning {
		kiro.stopAfterCheck(ctx)
	}
	catalog.Models = buildModels(list, agents)
	return catalog
}

func (kiro *Kiro) listModels(ctx context.Context) (modelList, error) {
	ctx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()
	output, err := kiro.cli(ctx, "chat", "--list-models", "--format", "json").Output()
	if err != nil {
		return modelList{}, fmt.Errorf("kiro could not list models: %w", err)
	}
	var list modelList
	if err := json.Unmarshal(output, &list); err != nil {
		return modelList{}, fmt.Errorf("kiro returned an unreadable model list: %w", err)
	}
	return list, nil
}

func (kiro *Kiro) agentOption(ctx context.Context) *harness.Option {
	connection, err := kiro.connection(ctx)
	if err != nil {
		return nil
	}
	var template configTemplate
	if connection.Call(ctx, templateMethod, struct{}{}, &template) != nil {
		return nil
	}
	for _, option := range template.ConfigOptions {
		if option.ID != agentConfigID || option.Type != "select" {
			continue
		}
		defaultAgent := currentValue(option)
		var choices []harness.Choice
		for _, choice := range option.Options {
			id := strings.TrimSpace(choice.Value)
			if id == "" {
				continue
			}
			label := strings.TrimSpace(choice.Name)
			if label == "" {
				label = id
			}
			choices = append(choices, harness.Choice{ID: id, Label: label, Description: strings.TrimSpace(choice.Description), IsDefault: id == defaultAgent})
		}
		if len(choices) < 2 {
			return nil
		}
		return &harness.Option{ID: agentConfigID, Label: "Agent", Choices: choices}
	}
	return nil
}

func buildModels(list modelList, agents *harness.Option) []harness.Model {
	defaultID := list.DefaultModel
	if defaultID == "" {
		defaultID = fallbackModel
	}
	withAgents := func(options []harness.Option) []harness.Option {
		if agents == nil {
			return options
		}
		return append(options, *agents)
	}
	defaultModel := harness.Model{ID: defaultModelID, Name: "Kiro default", IsDefault: true, Options: withAgents(nil), Alias: defaultID}
	models := []harness.Model{}
	listedDefault := false
	for _, listed := range list.Models {
		name := listed.ModelName
		if name == "" {
			name = listed.ModelID
		}
		if listed.ModelID == defaultID {
			defaultModel.Name = name
			defaultModel.CreditMultiplier = listed.RateMultiplier
			models = append(models, defaultModel)
			listedDefault = true
			continue
		}
		models = append(models, harness.Model{ID: listed.ModelID, Name: name, CreditMultiplier: listed.RateMultiplier, Options: withAgents(effortOptions(listed.ModelID))})
	}
	if !listedDefault {
		models = append([]harness.Model{defaultModel}, models...)
	}
	return models
}

func effortOptions(modelID string) []harness.Option {
	effort, found := modelEffort[modelID]
	if !found {
		return nil
	}
	choices := make([]harness.Choice, 0, len(effort.levels))
	for _, level := range effort.levels {
		choices = append(choices, harness.Choice{ID: level, Label: effortLabels[level], IsDefault: level == effort.defaultLevel})
	}
	return []harness.Option{{ID: effortOption, Label: "Reasoning", Choices: choices}}
}

func (kiro *Kiro) RunCommand(ctx context.Context, harnessSessionID string, command string) error {
	if command != "compact" {
		return fmt.Errorf("kiro has no /%s command", command)
	}
	connection, err := kiro.connection(ctx)
	if err != nil {
		return err
	}
	defer kiro.saveChatLater(harnessSessionID)
	return connection.Call(ctx, compactMethod, acp.SessionIDParams{SessionID: harnessSessionID}, nil)
}
