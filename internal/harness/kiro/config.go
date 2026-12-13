package kiro

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
)

const (
	modelConfigID  = "model"
	agentConfigID  = "mode"
	effortConfigID = "effortLevel"
	effortOption   = "reasoningEffort"
	defaultModelID = "default"
	fallbackModel  = "auto"
	advertWait     = 2 * time.Second
)

type sessionConfig struct {
	mutex   sync.Mutex
	options map[string]acp.ConfigOption
	changed chan struct{}
}

func newSessionConfig() *sessionConfig {
	return &sessionConfig{options: map[string]acp.ConfigOption{}, changed: make(chan struct{})}
}

func (config *sessionConfig) replace(options []acp.ConfigOption) {
	if len(options) == 0 {
		return
	}
	config.mutex.Lock()
	defer config.mutex.Unlock()
	for _, option := range options {
		config.options[option.ID] = option
	}
	close(config.changed)
	config.changed = make(chan struct{})
}

func (config *sessionConfig) lookup(id string) (acp.ConfigOption, bool, <-chan struct{}) {
	config.mutex.Lock()
	defer config.mutex.Unlock()
	option, found := config.options[id]
	return option, found, config.changed
}

func currentValue(option acp.ConfigOption) string {
	var value string
	json.Unmarshal(option.CurrentValue, &value)
	return value
}

func lists(option acp.ConfigOption, value string) bool {
	return slices.ContainsFunc(option.Options, func(choice acp.ConfigChoice) bool { return choice.Value == value })
}

func (kiro *Kiro) configFor(harnessSessionID string) *sessionConfig {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	config, found := kiro.configs[harnessSessionID]
	if !found {
		config = newSessionConfig()
		kiro.configs[harnessSessionID] = config
	}
	return config
}

func (kiro *Kiro) Configure(ctx context.Context, harnessSessionID string, selection harness.Selection) error {
	connection, err := kiro.connection(ctx)
	if err != nil {
		return err
	}
	config := kiro.configFor(harnessSessionID)
	set := func(configID string, value string) error {
		var result acp.ConfigOptionsUpdate
		params := acp.SetConfigOptionParams{SessionID: harnessSessionID, ConfigID: configID, Value: value}
		if err := connection.Call(ctx, acp.MethodSetConfigOption, params, &result); err != nil {
			return fmt.Errorf("kiro set %s: %w", configID, err)
		}
		config.replace(result.ConfigOptions)
		return nil
	}
	agentSwitched := false
	if agent := selection.Options[agentConfigID]; agent != "" {
		option, found, _ := config.lookup(agentConfigID)
		if found && currentValue(option) != agent && lists(option, agent) {
			if err := set(agentConfigID, agent); err != nil {
				return err
			}
			agentSwitched = true
		}
	}
	appliedModel, err := kiro.applyModel(ctx, config, selection.Model, agentSwitched, set)
	if err != nil {
		return err
	}
	if effort := selection.Options[effortOption]; effort != "" {
		kiro.applyEffort(ctx, config, appliedModel, effort, set)
	}
	return nil
}

func (kiro *Kiro) applyModel(ctx context.Context, config *sessionConfig, selected string, agentSwitched bool, set func(string, string) error) (string, error) {
	option, advertised, _ := config.lookup(modelConfigID)
	current := currentValue(option)
	isDefault := selected == "" || selected == defaultModelID
	if isDefault && !advertised && !agentSwitched {
		return current, nil
	}
	requested := selected
	if isDefault {
		requested = kiro.defaultModel(ctx)
	}
	if requested == current {
		return current, nil
	}
	return requested, set(modelConfigID, requested)
}

func (kiro *Kiro) applyEffort(ctx context.Context, config *sessionConfig, appliedModel string, effort string, set func(string, string) error) {
	deadline := time.NewTimer(advertWait)
	defer deadline.Stop()
	for {
		model, _, changed := config.lookup(modelConfigID)
		if appliedModel == "" || currentValue(model) == appliedModel {
			break
		}
		select {
		case <-changed:
		case <-deadline.C:
			return
		case <-ctx.Done():
			return
		}
	}
	option, found, _ := config.lookup(effortConfigID)
	if found && lists(option, effort) && currentValue(option) != effort {
		set(effortConfigID, effort)
	}
}
