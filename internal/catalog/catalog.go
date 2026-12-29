package catalog

import (
	_ "embed"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
)

//go:embed catalog.json
var catalogJSON []byte

type Provider struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	BaseURL  string `json:"baseUrl"`
	Logo     string `json:"logo"`
	Thinking string `json:"thinking"`
}

func (provider Provider) SessionHeader() string {
	if provider.ID == "commandcode" {
		return "CommandCode-Session-Id"
	}
	return ""
}

type Model struct {
	Name           string   `json:"name"`
	ContextLength  int      `json:"contextLength"`
	Tools          bool     `json:"tools"`
	Images         bool     `json:"images"`
	InputPrice     float64  `json:"inputPrice"`
	OutputPrice    float64  `json:"outputPrice"`
	CacheReadPrice float64  `json:"cacheReadPrice"`
	Reasoning      bool     `json:"reasoning"`
	Levels         []string `json:"levels"`
	Toggle         bool     `json:"toggle"`
	Interleaved    string   `json:"interleaved"`
}

type Catalog struct {
	PresetIDs []string                    `json:"presets"`
	Logos     []string                    `json:"logos"`
	Providers []Provider                  `json:"providers"`
	Models    map[string]map[string]Model `json:"models"`
}

var makerAliases = map[string]string{
	"x-ai":       "xai",
	"z-ai":       "zai",
	"mistralai":  "mistral",
	"meta-llama": "meta",
	"qwen":       "alibaba",
	"amazon":     "amazon-bedrock",
}

func Load() Catalog {
	var loaded Catalog
	if err := json.Unmarshal(catalogJSON, &loaded); err != nil {
		panic("catalog.json is not valid: " + err.Error())
	}
	return loaded
}

func (catalog Catalog) Presets() []Provider {
	presets := make([]Provider, 0, len(catalog.PresetIDs))
	for _, id := range catalog.PresetIDs {
		if provider, found := catalog.Provider(id); found {
			presets = append(presets, provider)
		}
	}
	return presets
}

func (catalog Catalog) Provider(id string) (Provider, bool) {
	for _, provider := range catalog.Providers {
		if provider.ID == id {
			return provider, true
		}
	}
	return Provider{}, false
}

func (catalog Catalog) Detect(baseURL string) (Provider, bool) {
	host := hostOf(baseURL)
	if host == "" {
		return Provider{}, false
	}
	for _, provider := range catalog.Providers {
		if hostOf(provider.BaseURL) == host {
			return provider, true
		}
	}
	return Provider{}, false
}

func (catalog Catalog) Model(providerID string, modelID string) (Model, bool) {
	model, found := catalog.Models[providerID][modelID]
	return model, found
}

func (catalog Catalog) MakerLogo(vendor string) string {
	maker := strings.TrimPrefix(strings.ToLower(vendor), "~")
	if alias, found := makerAliases[maker]; found {
		maker = alias
	}
	if maker == "" {
		return ""
	}
	if catalog.hasLogo(maker) {
		return maker
	}
	return ""
}

func (catalog Catalog) hasLogo(logo string) bool {
	return slices.Contains(catalog.Logos, logo)
}

func hostOf(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "127.0.0.1" {
		return "localhost"
	}
	return host
}
