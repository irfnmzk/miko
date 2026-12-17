package miko

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

const listTimeout = 30 * time.Second

var defaultReasoningLevels = []string{"low", "medium", "high"}

type listedModel struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	ContextLength       int      `json:"context_length"`
	SupportedParameters []string `json:"supported_parameters"`
	Pricing             *struct {
		Prompt         string `json:"prompt"`
		Completion     string `json:"completion"`
		InputCacheRead string `json:"input_cache_read"`
	} `json:"pricing"`
	Architecture *struct {
		InputModalities []string `json:"input_modalities"`
	} `json:"architecture"`
}

func (client endpointClient) listModels(ctx context.Context) ([]store.EndpointModel, error) {
	response, err := client.get(ctx, "/models")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	var listed struct {
		Data []listedModel `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&listed); err != nil {
		return nil, fmt.Errorf("read model list: %w", err)
	}
	models := make([]store.EndpointModel, 0, len(listed.Data))
	for _, model := range listed.Data {
		if model.ID != "" {
			models = append(models, toEndpointModel(model))
		}
	}
	return models, nil
}

func toEndpointModel(listed listedModel) store.EndpointModel {
	model := store.EndpointModel{
		ModelID:       listed.ID,
		Name:          listed.Name,
		Vendor:        vendorOf(listed.ID),
		ContextLength: listed.ContextLength,
		Tools:         listed.SupportedParameters == nil || slices.Contains(listed.SupportedParameters, "tools"),
	}
	if model.Name == "" {
		model.Name = listed.ID
	}
	if listed.Pricing != nil {
		model.InputPrice = pricePerToken(listed.Pricing.Prompt)
		model.OutputPrice = pricePerToken(listed.Pricing.Completion)
		model.CacheReadPrice = pricePerToken(listed.Pricing.InputCacheRead)
	}
	if listed.Architecture != nil {
		model.Images = slices.Contains(listed.Architecture.InputModalities, "image")
	}
	if slices.Contains(listed.SupportedParameters, "reasoning") {
		model.ReasoningLevels = defaultReasoningLevels
		model.ReasoningToggle = true
	}
	return model
}

func vendorOf(modelID string) string {
	vendor, _, found := strings.Cut(modelID, "/")
	if !found {
		return ""
	}
	return vendor
}

func pricePerToken(text string) float64 {
	price, err := strconv.ParseFloat(text, 64)
	if err != nil || price < 0 {
		return 0
	}
	return price
}

func ListModels(ctx context.Context, baseURL string, apiKey string) ([]store.EndpointModel, error) {
	client := endpointClient{http: &http.Client{Timeout: listTimeout}, baseURL: baseURL, apiKey: apiKey}
	return client.listModels(ctx)
}
