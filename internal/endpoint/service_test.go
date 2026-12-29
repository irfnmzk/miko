package endpoint

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/catalog"
	"github.com/irfnmzk/miko/internal/secret"
	"github.com/irfnmzk/miko/internal/store"
)

type fixture struct {
	service *Service
	store   *store.Store
	models  []store.EndpointModel
	fail    error
	seenKey string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	home := t.TempDir()
	database, err := store.Open(filepath.Join(home, "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	test := &fixture{store: database, models: []store.EndpointModel{
		{ModelID: "anthropic/claude", Name: "Claude", Tools: true, InputPrice: 0.000003},
		{ModelID: "acme/no-tools", Name: "No tools", Tools: false},
	}}
	test.service = NewService(Options{
		Store:  database,
		Sealer: secret.ForHome(home),
		ListModels: func(_ context.Context, _ string, key string) ([]store.EndpointModel, error) {
			test.seenKey = key
			return test.models, test.fail
		},
	})
	return test
}

func TestAddingAnEndpointChecksTheKeyByListingModels(t *testing.T) {
	test := newFixture(t)

	added, err := test.service.Add(context.Background(), api.CreateModelEndpointRequest{Name: "OpenRouter", BaseURL: "https://openrouter.ai/api/v1/", APIKey: "sk-1"})

	if err != nil || added.ModelCount != 2 || !added.HasKey || added.BaseURL != "https://openrouter.ai/api/v1" {
		t.Fatalf("unexpected endpoint %+v, %v", added, err)
	}
	access, _ := test.service.Access(context.Background(), added.ID)
	if access.APIKey != "sk-1" || test.seenKey != "sk-1" {
		t.Fatalf("the key did not round-trip: %q", access.APIKey)
	}
}

func TestAnEndpointThatCannotListModelsIsNotSaved(t *testing.T) {
	test := newFixture(t)
	test.fail = errors.New("401 unauthorized")

	_, err := test.service.Add(context.Background(), api.CreateModelEndpointRequest{Name: "OpenRouter", BaseURL: "https://openrouter.ai/api/v1", APIKey: "bad"})

	listed, _ := test.service.List(context.Background())
	if err == nil || len(listed) != 0 {
		t.Fatalf("expected a refusal and no endpoint, got %v and %d endpoints", err, len(listed))
	}
}

func TestPinsSurviveARefreshOfTheModelList(t *testing.T) {
	test := newFixture(t)
	added, _ := test.service.Add(context.Background(), api.CreateModelEndpointRequest{Name: "OpenRouter", BaseURL: "https://openrouter.ai/api/v1"})
	test.service.SetPinned(context.Background(), added.ID, api.PinEndpointModelRequest{ModelID: "anthropic/claude", Pinned: true})

	refreshed, err := test.service.Refresh(context.Background(), added.ID)

	if err != nil || refreshed.PinnedCount != 1 {
		t.Fatalf("expected the pin to survive, got %+v, %v", refreshed, err)
	}
	models, _ := test.service.Models(context.Background())
	if models[0].SelectionID != added.ID+"/anthropic/claude" || models[0].InputPerMillion != 3 {
		t.Fatalf("unexpected model %+v", models[0])
	}
}

func TestABaseURLMustBeHTTP(t *testing.T) {
	test := newFixture(t)

	_, err := test.service.Add(context.Background(), api.CreateModelEndpointRequest{Name: "Local", BaseURL: "localhost:11434"})

	if err == nil {
		t.Fatalf("expected a refusal")
	}
}

func TestADirectProviderIsDetectedAndItsModelsFilledFromTheCatalog(t *testing.T) {
	test := newFixture(t)
	modelID, known := anyCatalogModel(t, test.service, "deepseek")
	test.models = []store.EndpointModel{{ModelID: modelID, Name: modelID, Tools: true}}

	added, err := test.service.Add(context.Background(), api.CreateModelEndpointRequest{BaseURL: "https://api.deepseek.com", APIKey: "sk"})

	if err != nil || added.Name != "DeepSeek" || added.Provider != "deepseek" || added.Logo != "deepseek" {
		t.Fatalf("expected a detected DeepSeek endpoint, got %+v, %v", added, err)
	}
	models, _ := test.service.Models(context.Background())
	if models[0].ContextLength != known.ContextLength || models[0].Logo != "deepseek" {
		t.Fatalf("the model was not filled in: %+v", models[0])
	}
}

func TestCommandCodeAccessIncludesItsSessionHeader(t *testing.T) {
	test := newFixture(t)

	added, err := test.service.Add(context.Background(), api.CreateModelEndpointRequest{BaseURL: "https://api.commandcode.ai/provider/v1", APIKey: "sk"})
	if err != nil || added.Provider != "commandcode" {
		t.Fatalf("unexpected CommandCode endpoint %+v, %v", added, err)
	}
	access, err := test.service.Access(context.Background(), added.ID)
	if err != nil || access.SessionHeader != "CommandCode-Session-Id" {
		t.Fatalf("unexpected CommandCode access %+v, %v", access, err)
	}
}

func TestOpenRouterModelsGetTheirMakersLogo(t *testing.T) {
	test := newFixture(t)
	test.models = []store.EndpointModel{{ModelID: "anthropic/claude", Name: "Claude", Vendor: "anthropic", Tools: true}}

	test.service.Add(context.Background(), api.CreateModelEndpointRequest{Provider: "openrouter", BaseURL: "https://openrouter.ai/api/v1", APIKey: "sk"})

	models, _ := test.service.Models(context.Background())
	if models[0].Logo != "anthropic" {
		t.Fatalf("expected the Anthropic logo, got %q", models[0].Logo)
	}
}

func anyCatalogModel(t *testing.T, service *Service, providerID string) (string, catalog.Model) {
	t.Helper()
	for id, model := range service.catalog.Models[providerID] {
		return id, model
	}
	t.Fatalf("the catalog has no %s models", providerID)
	return "", catalog.Model{}
}

func TestDirectProviderModelsGetTheirCacheReadPrice(t *testing.T) {
	test := newFixture(t)
	modelID, known := anyCatalogModel(t, test.service, "deepseek")
	test.models = []store.EndpointModel{{ModelID: modelID, Name: modelID, Tools: true}}

	added, _ := test.service.Add(context.Background(), api.CreateModelEndpointRequest{Provider: "deepseek", BaseURL: "https://api.deepseek.com", APIKey: "sk"})

	model, found, _ := test.store.EndpointModel(context.Background(), added.ID, modelID)
	if !found || model.CacheReadPrice != known.CacheReadPrice || known.CacheReadPrice == 0 {
		t.Fatalf("expected the catalog cache price %v, got %+v", known.CacheReadPrice, model)
	}
}

func TestDirectProviderModelsGetReasoningLevelsAndReplayFromTheCatalog(t *testing.T) {
	test := newFixture(t)
	modelID := ""
	for id, model := range test.service.catalog.Models["deepseek"] {
		if model.Reasoning && len(model.Levels) > 0 {
			modelID = id
		}
	}
	if modelID == "" {
		t.Fatalf("the catalog has no reasoning deepseek model")
	}
	test.models = []store.EndpointModel{{ModelID: modelID, Name: modelID, Tools: true}}

	added, _ := test.service.Add(context.Background(), api.CreateModelEndpointRequest{Provider: "deepseek", BaseURL: "https://api.deepseek.com", APIKey: "sk"})

	model, _, _ := test.store.EndpointModel(context.Background(), added.ID, modelID)
	access, _ := test.service.Access(context.Background(), added.ID)
	if len(model.ReasoningLevels) == 0 || model.Interleaved != "reasoning_content" || access.Thinking != "deepseek" {
		t.Fatalf("unexpected model %+v and thinking %q", model, access.Thinking)
	}
}

func TestMarkingAModelAsSeeingImagesSurvivesARefresh(t *testing.T) {
	test := newFixture(t)
	test.models = []store.EndpointModel{{ModelID: "llava", Name: "llava", Tools: true}}
	added, _ := test.service.Add(context.Background(), api.CreateModelEndpointRequest{Name: "Ollama", BaseURL: "http://localhost:11434/v1"})

	test.service.SetVision(context.Background(), added.ID, api.SetModelVisionRequest{ModelID: "llava", Images: true})
	test.service.Refresh(context.Background(), added.ID)

	models, _ := test.service.Models(context.Background())
	if !models[0].Images {
		t.Fatalf("the vision mark was lost")
	}
	test.service.SetVision(context.Background(), added.ID, api.SetModelVisionRequest{ModelID: "llava", Images: false})
	models, _ = test.service.Models(context.Background())
	if models[0].Images {
		t.Fatalf("the model is still marked as seeing images")
	}
}
