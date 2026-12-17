package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"
)

const (
	catalogURL  = "https://models.dev/api.json"
	logoURL     = "https://models.dev/logos/%s.svg"
	catalogFile = "internal/catalog/catalog.json"
	logoFolder  = "web/public/logos"
	unknownLogo = "this-provider-does-not-exist"
)

type preset struct {
	id       string
	name     string
	baseURL  string
	logo     string
	thinking string
}

var presets = []preset{
	{id: "openrouter", thinking: "openrouter"},
	{id: "openai", baseURL: "https://api.openai.com/v1"},
	{id: "google", baseURL: "https://generativelanguage.googleapis.com/v1beta/openai"},
	{id: "deepseek", thinking: "deepseek"},
	{id: "moonshotai", thinking: "deepseek"},
	{id: "zai", thinking: "zai"},
	{id: "alibaba", thinking: "qwen"},
	{id: "mistral", baseURL: "https://api.mistral.ai/v1"},
	{id: "xai", name: "xAI", baseURL: "https://api.x.ai/v1"},
	{id: "groq", baseURL: "https://api.groq.com/openai/v1"},
	{id: "togetherai", baseURL: "https://api.together.xyz/v1"},
	{id: "fireworks-ai"},
	{id: "cerebras", baseURL: "https://api.cerebras.ai/v1"},
	{id: "deepinfra", baseURL: "https://api.deepinfra.com/v1/openai"},
	{id: "nvidia"},
	{id: "minimax", name: "MiniMax", baseURL: "https://api.minimax.io/v1"},
	{id: "huggingface"},
	{id: "ollama-cloud"},
	{id: "ollama", name: "Ollama", baseURL: "http://localhost:11434/v1", logo: "ollama-cloud"},
	{id: "lmstudio", name: "LM Studio"},
}

var makerLogos = []string{
	"anthropic", "meta", "cohere", "perplexity", "xiaomi", "stepfun", "liquid",
	"thinkingmachines", "amazon-bedrock", "inception",
}

type sourceProvider struct {
	Name   string                 `json:"name"`
	API    string                 `json:"api"`
	Models map[string]sourceModel `json:"models"`
}

type sourceModel struct {
	Name             string            `json:"name"`
	ToolCall         bool              `json:"tool_call"`
	Reasoning        bool              `json:"reasoning"`
	ReasoningOptions []reasoningOption `json:"reasoning_options"`
	Interleaved      json.RawMessage   `json:"interleaved"`
	Limit            struct {
		Context int `json:"context"`
	} `json:"limit"`
	Cost struct {
		Input     float64 `json:"input"`
		Output    float64 `json:"output"`
		CacheRead float64 `json:"cache_read"`
	} `json:"cost"`
	Modalities struct {
		Input []string `json:"input"`
	} `json:"modalities"`
}

type reasoningOption struct {
	Type   string   `json:"type"`
	Values []string `json:"values"`
}

type Catalog struct {
	Presets   []string                    `json:"presets"`
	Logos     []string                    `json:"logos"`
	Providers []Provider                  `json:"providers"`
	Models    map[string]map[string]Model `json:"models"`
}

type Provider struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	BaseURL  string `json:"baseUrl"`
	Logo     string `json:"logo"`
	Thinking string `json:"thinking,omitempty"`
}

type Model struct {
	Name           string   `json:"name"`
	ContextLength  int      `json:"contextLength"`
	Tools          bool     `json:"tools"`
	Images         bool     `json:"images"`
	InputPrice     float64  `json:"inputPrice"`
	OutputPrice    float64  `json:"outputPrice"`
	CacheReadPrice float64  `json:"cacheReadPrice"`
	Reasoning      bool     `json:"reasoning,omitempty"`
	Levels         []string `json:"levels,omitempty"`
	Toggle         bool     `json:"toggle,omitempty"`
	Interleaved    string   `json:"interleaved,omitempty"`
}

func main() {
	client := &http.Client{Timeout: time.Minute}
	source, err := readSource(client)
	if err != nil {
		log.Fatal(err)
	}
	fallback, err := download(client, fmt.Sprintf(logoURL, unknownLogo))
	if err != nil {
		log.Fatal(err)
	}
	logos := newLogoSaver(client, fallback)
	catalog := buildCatalog(source, logos)
	for _, maker := range makerLogos {
		logos.save(maker)
	}
	catalog.Logos = logos.list()
	if err := writeCatalog(catalog); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d providers, %d presets, %d logos\n", len(catalog.Providers), len(catalog.Presets), len(logos.saved))
}

func readSource(client *http.Client) (map[string]sourceProvider, error) {
	body, err := download(client, catalogURL)
	if err != nil {
		return nil, err
	}
	var source map[string]sourceProvider
	if err := json.Unmarshal(body, &source); err != nil {
		return nil, fmt.Errorf("read models.dev catalog: %w", err)
	}
	return source, nil
}

func buildCatalog(source map[string]sourceProvider, logos *logoSaver) Catalog {
	catalog := Catalog{Models: map[string]map[string]Model{}}
	presetIDs := map[string]bool{}
	for _, chosen := range presets {
		provider := presetProvider(chosen, source[chosen.id])
		provider.Logo = logos.save(firstNonEmpty(chosen.logo, chosen.id))
		catalog.Presets = append(catalog.Presets, provider.ID)
		catalog.Providers = append(catalog.Providers, provider)
		presetIDs[chosen.id] = true
		catalog.Models[chosen.id] = convertModels(source[chosen.id].Models)
	}
	for _, id := range sortedKeys(source) {
		if presetIDs[id] || source[id].API == "" {
			continue
		}
		catalog.Providers = append(catalog.Providers, Provider{ID: id, Name: source[id].Name, BaseURL: source[id].API})
	}
	return catalog
}

func presetProvider(chosen preset, source sourceProvider) Provider {
	return Provider{
		ID:       chosen.id,
		Name:     firstNonEmpty(chosen.name, source.Name),
		BaseURL:  firstNonEmpty(chosen.baseURL, source.API),
		Thinking: chosen.thinking,
	}
}

func convertModels(source map[string]sourceModel) map[string]Model {
	models := map[string]Model{}
	for id, model := range source {
		models[id] = Model{
			Name:           model.Name,
			ContextLength:  model.Limit.Context,
			Tools:          model.ToolCall,
			Images:         slices.Contains(model.Modalities.Input, "image"),
			InputPrice:     model.Cost.Input / 1_000_000,
			OutputPrice:    model.Cost.Output / 1_000_000,
			CacheReadPrice: model.Cost.CacheRead / 1_000_000,
			Reasoning:      model.Reasoning,
			Levels:         effortLevels(model.ReasoningOptions),
			Toggle:         hasToggle(model.ReasoningOptions),
			Interleaved:    interleavedField(model.Interleaved),
		}
	}
	return models
}

func effortLevels(options []reasoningOption) []string {
	for _, option := range options {
		if option.Type == "effort" {
			return option.Values
		}
	}
	return nil
}

func hasToggle(options []reasoningOption) bool {
	return slices.ContainsFunc(options, func(option reasoningOption) bool { return option.Type == "toggle" })
}

func interleavedField(raw json.RawMessage) string {
	var interleaved struct {
		Field string `json:"field"`
	}
	if json.Unmarshal(raw, &interleaved) != nil {
		return ""
	}
	return interleaved.Field
}

type logoSaver struct {
	client   *http.Client
	fallback []byte
	saved    map[string]bool
}

func newLogoSaver(client *http.Client, fallback []byte) *logoSaver {
	return &logoSaver{client: client, fallback: fallback, saved: map[string]bool{}}
}

func (saver *logoSaver) save(id string) string {
	if saver.saved[id] {
		return id
	}
	logo, err := download(saver.client, fmt.Sprintf(logoURL, id))
	if err != nil || bytes.Equal(logo, saver.fallback) {
		return ""
	}
	if err := os.MkdirAll(logoFolder, 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(logoFolder, id+".svg"), logo, 0o644); err != nil {
		log.Fatal(err)
	}
	saver.saved[id] = true
	return id
}

func (saver *logoSaver) list() []string {
	logos := make([]string, 0, len(saver.saved))
	for id := range saver.saved {
		logos = append(logos, id)
	}
	sort.Strings(logos)
	return logos
}

func writeCatalog(catalog Catalog) error {
	encoded, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		return fmt.Errorf("encode catalog: %w", err)
	}
	return os.WriteFile(catalogFile, append(encoded, '\n'), 0o644)
}

func download(client *http.Client, url string) ([]byte, error) {
	response, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", url, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: status %d", url, response.StatusCode)
	}
	return io.ReadAll(response.Body)
}

func sortedKeys(source map[string]sourceProvider) []string {
	keys := make([]string, 0, len(source))
	for key := range source {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
