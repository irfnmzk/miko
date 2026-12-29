package miko

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	harnessID   = "miko"
	harnessName = "miko"
	compactName = "compact"
)

var errNoModel = errors.New("no model is connected. Connect one in Settings → Harnesses → miko")

type Access struct {
	Name          string
	BaseURL       string
	APIKey        string
	Thinking      string
	SessionHeader string
}

type Options struct {
	Store      *store.Store
	Endpoint   func(ctx context.Context, endpointID string) (Access, error)
	Machines   harness.MachineFinder
	Background harness.Backgrounder
	Foreground time.Duration
	Listener   harness.Listener
	Now        func() time.Time
}

type Agent struct {
	options  Options
	http     *http.Client
	mutex    sync.Mutex
	sessions map[string]*sessionState
}

func New(options Options) *Agent {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Agent{options: options, http: &http.Client{}, sessions: map[string]*sessionState{}}
}

func (agent *Agent) ID() string {
	return harnessID
}

func (agent *Agent) CostUnit() string {
	return harness.UnitDollars
}

func (agent *Agent) Catalog(ctx context.Context) harness.Catalog {
	catalog := harness.Catalog{
		ID:            harnessID,
		Name:          harnessName,
		Models:        []harness.Model{},
		SlashCommands: []harness.SlashCommand{{Name: compactName, Description: "Summarize the chat so far to free up context"}},
	}
	models, err := agent.options.Store.PinnedEndpointModels(ctx)
	if err != nil {
		catalog.Problem = err.Error()
		return catalog
	}
	for index, model := range models {
		catalog.Models = append(catalog.Models, harness.Model{
			ID:        SelectionID(model.EndpointID, model.ModelID),
			Name:      model.Name,
			Logo:      model.Logo,
			Images:    model.Images,
			IsDefault: index == 0,
			Options:   reasoningOptions(model),
		})
	}
	catalog.Available = len(catalog.Models) > 0
	if !catalog.Available {
		catalog.Problem = errNoModel.Error() + "."
	}
	return catalog
}

func (agent *Agent) NewSession(ctx context.Context, setup harness.Setup) (string, error) {
	id := newSessionID()
	if err := agent.options.Store.CreateMikoSession(ctx, store.MikoSession{ID: id, CreatedAt: agent.options.Now()}); err != nil {
		return "", err
	}
	agent.remember(id, setup)
	return id, nil
}

func (agent *Agent) ResumeSession(ctx context.Context, harnessSessionID string, setup harness.Setup) error {
	if _, err := agent.options.Store.MikoSession(ctx, harnessSessionID); err != nil {
		return fmt.Errorf("resume miko session %s: %w", harnessSessionID, err)
	}
	agent.remember(harnessSessionID, setup)
	return nil
}

func (agent *Agent) Configure(ctx context.Context, harnessSessionID string, selection harness.Selection) error {
	if state, err := agent.state(harnessSessionID); err == nil {
		state.setReasoning(selection.Options[reasoningOptionID])
	}
	if selection.Model == "" {
		return nil
	}
	return agent.options.Store.SetMikoSessionModel(ctx, harnessSessionID, selection.Model)
}

func (agent *Agent) Prompt(ctx context.Context, harnessSessionID string, prompt harness.Prompt) (harness.StopReason, error) {
	state, err := agent.state(harnessSessionID)
	if err != nil {
		return "", err
	}
	return state.run(ctx, func(ctx context.Context) (harness.StopReason, error) {
		return agent.runTurn(ctx, state, prompt)
	})
}

func (agent *Agent) RunCommand(ctx context.Context, harnessSessionID string, command string) error {
	if command != compactName {
		return fmt.Errorf("unknown command %s", command)
	}
	state, err := agent.state(harnessSessionID)
	if err != nil {
		return err
	}
	_, err = state.run(ctx, func(ctx context.Context) (harness.StopReason, error) {
		return harness.StopEndTurn, agent.compactNow(ctx, state)
	})
	return err
}

func (agent *Agent) Cancel(harnessSessionID string) error {
	agent.mutex.Lock()
	state := agent.sessions[harnessSessionID]
	agent.mutex.Unlock()
	if state != nil {
		state.cancel()
	}
	return nil
}

func (agent *Agent) Close(ctx context.Context) error {
	agent.mutex.Lock()
	sessions := agent.sessions
	agent.sessions = map[string]*sessionState{}
	agent.mutex.Unlock()
	for _, state := range sessions {
		state.cancel()
		state.closeTools()
	}
	return nil
}

func (agent *Agent) remember(id string, setup harness.Setup) {
	agent.mutex.Lock()
	defer agent.mutex.Unlock()
	if existing, found := agent.sessions[id]; found {
		existing.replaceSetup(setup)
		return
	}
	agent.sessions[id] = newSessionState(id, setup)
}

func (agent *Agent) state(id string) (*sessionState, error) {
	agent.mutex.Lock()
	defer agent.mutex.Unlock()
	state, found := agent.sessions[id]
	if !found {
		return nil, fmt.Errorf("miko session %s is not open", id)
	}
	return state, nil
}

func (agent *Agent) emit(sessionID string, event harness.Event) {
	if agent.options.Listener == nil {
		return
	}
	event.HarnessSessionID = sessionID
	agent.options.Listener(event)
}
