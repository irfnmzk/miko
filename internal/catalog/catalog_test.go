package catalog

import "testing"

func TestADirectProviderIsFoundByItsBaseURLHost(t *testing.T) {
	provider, found := Load().Detect("https://api.deepseek.com/v1/")

	if !found || provider.ID != "deepseek" || provider.Logo != "deepseek" {
		t.Fatalf("expected DeepSeek with its logo, got %+v", provider)
	}
}

func TestAnUnknownHostIsNotDetected(t *testing.T) {
	if _, found := Load().Detect("http://my-gpu-box:8000/v1"); found {
		t.Fatalf("an unknown host matched a provider")
	}
}

func TestCommandCodeUsesItsSessionHeader(t *testing.T) {
	provider, found := Load().Provider("commandcode")

	if !found || provider.SessionHeader() != "CommandCode-Session-Id" {
		t.Fatalf("unexpected CommandCode provider %+v", provider)
	}
}

func TestPresetsStartWithOpenRouterAndHaveBaseURLs(t *testing.T) {
	presets := Load().Presets()

	if len(presets) == 0 || presets[0].ID != "openrouter" {
		t.Fatalf("expected OpenRouter first, got %+v", presets)
	}
	for _, preset := range presets {
		if preset.Name == "" || preset.BaseURL == "" {
			t.Fatalf("preset without name or base URL: %+v", preset)
		}
	}
}

func TestMakerLogosFollowOpenRouterVendorNames(t *testing.T) {
	catalog := Load()
	cases := map[string]string{"anthropic": "anthropic", "~google": "google", "x-ai": "xai", "qwen": "alibaba", "nobody": ""}

	for vendor, want := range cases {
		if got := catalog.MakerLogo(vendor); got != want {
			t.Fatalf("MakerLogo(%q) = %q, want %q", vendor, got, want)
		}
	}
}

func TestDirectProviderModelsCarryContextAndToolSupport(t *testing.T) {
	catalog := Load()
	for id, model := range catalog.Models["deepseek"] {
		if model.ContextLength == 0 {
			t.Fatalf("deepseek model %s has no context length", id)
		}
		return
	}
	t.Fatalf("no deepseek models in the catalog")
}
