package session

import (
	"context"
	"encoding/json"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) Harnesses(ctx context.Context) []api.HarnessCatalog {
	catalogs := make([]api.HarnessCatalog, 0, len(service.options.Harnesses))
	for _, candidate := range service.options.Harnesses {
		catalogs = append(catalogs, toAPICatalog(candidate.Catalog(ctx), candidate.CostUnit()))
	}
	return catalogs
}

func (service *Service) SetSelection(ctx context.Context, sessionID string, request api.SelectionRequest) (api.Session, error) {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return api.Session{}, err
	}
	harnessID, err := service.validHarness(request.Harness)
	if err != nil {
		return api.Session{}, err
	}
	if err := service.applySelection(ctx, record, harnessID, request); err != nil {
		return api.Session{}, err
	}
	service.publishSession(ctx, sessionID)
	updated, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return api.Session{}, err
	}
	return service.toAPISession(updated), nil
}

func (service *Service) applySelection(ctx context.Context, record store.Session, harnessID string, request api.SelectionRequest) error {
	if record.HarnessSessionID != "" && harnessID != record.Harness {
		return service.switchHarness(ctx, record, harnessID, request)
	}
	return service.options.Store.SetSelection(ctx, record.ID, harnessID, request.Model, encodeOptions(request.ModelOptions))
}

func (service *Service) validHarness(id string) (string, error) {
	if id == "" && len(service.options.Harnesses) == 0 {
		return "", nil
	}
	if id == "" {
		return service.defaultHarness().ID(), nil
	}
	if service.harnessFor(id) == nil {
		return "", problem.New("Unknown agent " + id + ".")
	}
	return id, nil
}

func (service *Service) defaultHarness() harness.Harness {
	for _, candidate := range service.options.Harnesses {
		if candidate.Catalog(context.Background()).Available {
			return candidate
		}
	}
	return service.options.Harnesses[0]
}

func (service *Service) harnessFor(id string) harness.Harness {
	for _, candidate := range service.options.Harnesses {
		if candidate.ID() == id {
			return candidate
		}
	}
	return nil
}

func (service *Service) sessionHarness(record store.Session) harness.Harness {
	if found := service.harnessFor(record.Harness); found != nil {
		return found
	}
	return service.defaultHarness()
}

func encodeOptions(options map[string]string) string {
	if len(options) == 0 {
		return ""
	}
	return encode(options)
}

func decodeOptions(encoded string) map[string]string {
	options := map[string]string{}
	json.Unmarshal([]byte(encoded), &options)
	return options
}

func toAPICatalog(catalog harness.Catalog, costUnit string) api.HarnessCatalog {
	converted := api.HarnessCatalog{
		ID:            catalog.ID,
		Name:          catalog.Name,
		CostUnit:      costUnit,
		Available:     catalog.Available,
		Problem:       catalog.Problem,
		Models:        make([]api.HarnessModel, 0, len(catalog.Models)),
		SlashCommands: make([]api.SlashCommand, 0, len(catalog.SlashCommands)),
	}
	for _, model := range catalog.Models {
		options := make([]api.HarnessOption, 0, len(model.Options))
		for _, option := range model.Options {
			choices := make([]api.HarnessChoice, 0, len(option.Choices))
			for _, choice := range option.Choices {
				choices = append(choices, api.HarnessChoice{ID: choice.ID, Label: choice.Label, Description: choice.Description, IsDefault: choice.IsDefault})
			}
			options = append(options, api.HarnessOption{ID: option.ID, Label: option.Label, Choices: choices})
		}
		converted.Models = append(converted.Models, api.HarnessModel{ID: model.ID, Name: model.Name, IsDefault: model.IsDefault, CreditMultiplier: model.CreditMultiplier, Logo: model.Logo, Images: model.Images, Options: options})
	}
	for _, command := range catalog.SlashCommands {
		converted.SlashCommands = append(converted.SlashCommands, api.SlashCommand{Name: command.Name, Description: command.Description})
	}
	return converted
}

func (service *Service) RunCommand(ctx context.Context, sessionID string, name string) error {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return err
	}
	if record.HarnessSessionID == "" {
		return problem.New("Send a message first; there is nothing to " + name + " yet.")
	}
	if service.isRunning(sessionID) {
		return ErrTurnRunning
	}
	agent := service.sessionHarness(record)
	if err := agent.ResumeSession(ctx, record.HarnessSessionID, service.setupFor(ctx, record)); err != nil {
		return err
	}
	commandCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	if err := agent.RunCommand(commandCtx, record.HarnessSessionID, name); err != nil {
		return err
	}
	notice := service.newItem(sessionID, "notice")
	notice.Text = "Ran /" + name + "."
	return service.addItem(ctx, notice)
}
