package endpoint

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/catalog"
	"github.com/irfnmzk/miko/internal/harness/miko"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/secret"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	refreshEvery = 24 * time.Hour
	checkEvery   = time.Hour
	perMillion   = 1_000_000
	openRouterID = "openrouter"
)

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store      *store.Store
	Sealer     *secret.Sealer
	Publisher  Publisher
	ListModels func(ctx context.Context, baseURL string, apiKey string) ([]store.EndpointModel, error)
	Now        func() time.Time
}

type Service struct {
	options Options
	catalog catalog.Catalog
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.ListModels == nil {
		options.ListModels = miko.ListModels
	}
	return &Service{options: options, catalog: catalog.Load()}
}

func (service *Service) List(ctx context.Context) ([]api.ModelEndpoint, error) {
	endpoints, err := service.options.Store.ModelEndpoints(ctx)
	if err != nil {
		return nil, err
	}
	listed := make([]api.ModelEndpoint, 0, len(endpoints))
	for _, endpoint := range endpoints {
		models, err := service.options.Store.EndpointModels(ctx, endpoint.ID)
		if err != nil {
			return nil, err
		}
		listed = append(listed, service.toAPIEndpoint(endpoint, models))
	}
	return listed, nil
}

func (service *Service) Providers() []api.ModelProvider {
	presets := service.catalog.Presets()
	providers := make([]api.ModelProvider, 0, len(presets))
	for _, preset := range presets {
		providers = append(providers, api.ModelProvider{ID: preset.ID, Name: preset.Name, BaseURL: preset.BaseURL, Logo: preset.Logo})
	}
	return providers
}

func (service *Service) Add(ctx context.Context, request api.CreateModelEndpointRequest) (api.ModelEndpoint, error) {
	name, baseURL, key := strings.TrimSpace(request.Name), normalizeBaseURL(request.BaseURL), strings.TrimSpace(request.APIKey)
	provider := service.providerFor(request.Provider, baseURL)
	if name == "" {
		name = provider.Name
	}
	if name == "" || baseURL == "" {
		return api.ModelEndpoint{}, problem.New("Give the endpoint a name and its base URL.")
	}
	if !validBaseURL(baseURL) {
		return api.ModelEndpoint{}, problem.New("The base URL must start with http:// or https://.")
	}
	models, err := service.options.ListModels(ctx, baseURL, key)
	if err != nil {
		return api.ModelEndpoint{}, problem.New("miko couldn't list the models: " + err.Error())
	}
	sealed, err := service.seal(key)
	if err != nil {
		return api.ModelEndpoint{}, err
	}
	now := service.options.Now()
	endpoint := store.ModelEndpoint{ID: newID(), Name: name, BaseURL: baseURL, Provider: provider.ID, SealedKey: sealed, ModelsCheckedAt: now, CreatedAt: now}
	if err := service.options.Store.CreateModelEndpoint(ctx, endpoint); err != nil {
		return api.ModelEndpoint{}, err
	}
	models = service.enrich(endpoint, models)
	if err := service.options.Store.ReplaceEndpointModels(ctx, endpoint.ID, models); err != nil {
		return api.ModelEndpoint{}, err
	}
	service.publish()
	return service.toAPIEndpoint(endpoint, models), nil
}

func (service *Service) Remove(ctx context.Context, id string) error {
	if err := service.options.Store.DeleteModelEndpoint(ctx, id); err != nil {
		return err
	}
	service.publish()
	return nil
}

func (service *Service) Refresh(ctx context.Context, id string) (api.ModelEndpoint, error) {
	endpoint, err := service.options.Store.ModelEndpoint(ctx, id)
	if err != nil {
		return api.ModelEndpoint{}, err
	}
	service.refresh(ctx, endpoint)
	endpoint, err = service.options.Store.ModelEndpoint(ctx, id)
	if err != nil {
		return api.ModelEndpoint{}, err
	}
	models, err := service.options.Store.EndpointModels(ctx, id)
	if err != nil {
		return api.ModelEndpoint{}, err
	}
	return service.toAPIEndpoint(endpoint, models), nil
}

func (service *Service) Models(ctx context.Context) ([]api.EndpointModel, error) {
	endpoints, err := service.options.Store.ModelEndpoints(ctx)
	if err != nil {
		return nil, err
	}
	listed := []api.EndpointModel{}
	for _, endpoint := range endpoints {
		models, err := service.options.Store.EndpointModels(ctx, endpoint.ID)
		if err != nil {
			return nil, err
		}
		for _, model := range models {
			listed = append(listed, toAPIModel(endpoint.Name, model))
		}
	}
	return listed, nil
}

func (service *Service) SetPinned(ctx context.Context, endpointID string, request api.PinEndpointModelRequest) error {
	if err := service.options.Store.SetEndpointModelPinned(ctx, endpointID, request.ModelID, request.Pinned); err != nil {
		return err
	}
	service.publish()
	return nil
}

func (service *Service) SetVision(ctx context.Context, endpointID string, request api.SetModelVisionRequest) error {
	if err := service.options.Store.SetEndpointModelVision(ctx, endpointID, request.ModelID, request.Images); err != nil {
		return err
	}
	service.publish()
	return nil
}

func (service *Service) Access(ctx context.Context, endpointID string) (miko.Access, error) {
	endpoint, err := service.options.Store.ModelEndpoint(ctx, endpointID)
	if err != nil {
		return miko.Access{}, problem.New("The model's endpoint was removed. Pick another model.")
	}
	key, err := service.open(endpoint.SealedKey)
	if err != nil {
		return miko.Access{}, err
	}
	provider := service.providerFor(endpoint.Provider, endpoint.BaseURL)
	return miko.Access{
		Name:          endpoint.Name,
		BaseURL:       endpoint.BaseURL,
		APIKey:        key,
		Thinking:      provider.Thinking,
		SessionHeader: provider.SessionHeader(),
	}, nil
}

func (service *Service) Run(ctx context.Context) {
	service.refreshAll(ctx)
	ticker := time.NewTicker(checkEvery)
	defer ticker.Stop()
	for {
		service.refreshStale(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (service *Service) refreshAll(ctx context.Context) {
	endpoints, err := service.options.Store.ModelEndpoints(ctx)
	if err != nil {
		log.Print(err)
		return
	}
	for _, endpoint := range endpoints {
		service.refresh(ctx, endpoint)
	}
}

func (service *Service) refreshStale(ctx context.Context) {
	endpoints, err := service.options.Store.ModelEndpoints(ctx)
	if err != nil {
		log.Print(err)
		return
	}
	for _, endpoint := range endpoints {
		if service.options.Now().Sub(endpoint.ModelsCheckedAt) >= refreshEvery {
			service.refresh(ctx, endpoint)
		}
	}
}

func (service *Service) refresh(ctx context.Context, endpoint store.ModelEndpoint) {
	key, err := service.open(endpoint.SealedKey)
	if err != nil {
		log.Print(err)
		return
	}
	models, err := service.options.ListModels(ctx, endpoint.BaseURL, key)
	problemText := ""
	if err != nil {
		problemText = err.Error()
	} else if err := service.options.Store.ReplaceEndpointModels(ctx, endpoint.ID, service.enrich(endpoint, models)); err != nil {
		problemText = err.Error()
	}
	if err := service.options.Store.SetModelEndpointChecked(ctx, endpoint.ID, service.options.Now(), problemText); err != nil {
		log.Print(err)
	}
	service.publish()
}

func (service *Service) providerFor(requested string, baseURL string) catalog.Provider {
	if provider, found := service.catalog.Provider(requested); found {
		return provider
	}
	provider, _ := service.catalog.Detect(baseURL)
	return provider
}

func (service *Service) enrich(endpoint store.ModelEndpoint, models []store.EndpointModel) []store.EndpointModel {
	provider := service.providerFor(endpoint.Provider, endpoint.BaseURL)
	enriched := make([]store.EndpointModel, 0, len(models))
	for _, model := range models {
		if known, found := service.catalog.Model(provider.ID, model.ModelID); found {
			model = withCatalogFacts(model, known, provider.ID != openRouterID)
		}
		model.Logo = service.catalog.MakerLogo(model.Vendor)
		if model.Logo == "" {
			model.Logo = provider.Logo
		}
		enriched = append(enriched, model)
	}
	return enriched
}

func withCatalogFacts(model store.EndpointModel, known catalog.Model, trustToolSupport bool) store.EndpointModel {
	if model.Name == "" || model.Name == model.ModelID {
		model.Name = known.Name
	}
	if model.ContextLength == 0 {
		model.ContextLength = known.ContextLength
	}
	if model.InputPrice == 0 && model.OutputPrice == 0 {
		model.InputPrice, model.OutputPrice = known.InputPrice, known.OutputPrice
	}
	if model.CacheReadPrice == 0 {
		model.CacheReadPrice = known.CacheReadPrice
	}
	if trustToolSupport {
		model.Tools = known.Tools
	}
	model.Images = model.Images || known.Images
	if known.Reasoning {
		model.ReasoningLevels, model.ReasoningToggle = known.Levels, known.Toggle
		model.Interleaved = known.Interleaved
	}
	return model
}

func (service *Service) providerLogo(endpoint store.ModelEndpoint) string {
	return service.providerFor(endpoint.Provider, endpoint.BaseURL).Logo
}

func (service *Service) seal(key string) ([]byte, error) {
	if key == "" {
		return nil, nil
	}
	return service.options.Sealer.Seal([]byte(key))
}

func (service *Service) open(sealed []byte) (string, error) {
	if len(sealed) == 0 {
		return "", nil
	}
	key, err := service.options.Sealer.Open(sealed)
	if err != nil {
		return "", err
	}
	return string(key), nil
}

func (service *Service) publish() {
	if service.options.Publisher != nil {
		service.options.Publisher.Publish(api.Event{Type: api.EventHarnessesChanged})
	}
}

func (service *Service) toAPIEndpoint(endpoint store.ModelEndpoint, models []store.EndpointModel) api.ModelEndpoint {
	listed := api.ModelEndpoint{
		ID:         endpoint.ID,
		Name:       endpoint.Name,
		BaseURL:    endpoint.BaseURL,
		Provider:   endpoint.Provider,
		Logo:       service.providerLogo(endpoint),
		HasKey:     len(endpoint.SealedKey) > 0,
		ModelCount: len(models),
		Problem:    endpoint.Problem,
	}
	if !endpoint.ModelsCheckedAt.IsZero() {
		listed.CheckedAt = endpoint.ModelsCheckedAt.UTC().Format(time.RFC3339)
	}
	for _, model := range models {
		if model.Pinned {
			listed.PinnedCount++
		}
	}
	return listed
}

func toAPIModel(endpointName string, model store.EndpointModel) api.EndpointModel {
	return api.EndpointModel{
		EndpointID:       model.EndpointID,
		EndpointName:     endpointName,
		ModelID:          model.ModelID,
		SelectionID:      miko.SelectionID(model.EndpointID, model.ModelID),
		Name:             model.Name,
		Vendor:           model.Vendor,
		ContextLength:    model.ContextLength,
		InputPerMillion:  model.InputPrice * perMillion,
		OutputPerMillion: model.OutputPrice * perMillion,
		Tools:            model.Tools,
		Images:           model.Images,
		Pinned:           model.Pinned,
		Logo:             model.Logo,
	}
}

func normalizeBaseURL(raw string) string {
	return strings.TrimRight(strings.TrimSpace(raw), "/")
}

func validBaseURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func newID() string {
	buffer := make([]byte, 8)
	rand.Read(buffer)
	return hex.EncodeToString(buffer)
}
