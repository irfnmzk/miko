package miko

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/irfnmzk/miko/internal/store"
)

var deepseekFlash = store.EndpointModel{InputPrice: 0.15e-6, OutputPrice: 0.6e-6, CacheReadPrice: 0.003e-6}

func usageFrom(t *testing.T, raw string) tokenUsage {
	t.Helper()
	var usage tokenUsage
	if err := json.Unmarshal([]byte(raw), &usage); err != nil {
		t.Fatalf("decode usage: %v", err)
	}
	return usage
}

func closeTo(got float64, want float64) bool {
	return math.Abs(got-want) < 1e-12
}

func TestDeepSeekCacheHitsAreChargedAtTheCachePrice(t *testing.T) {
	usage := usageFrom(t, `{"prompt_tokens":1000000,"completion_tokens":100000,"prompt_cache_hit_tokens":900000,"prompt_cache_miss_tokens":100000}`)

	cost := costOf(usage, deepseekFlash)

	want := 100000*0.15e-6 + 900000*0.003e-6 + 100000*0.6e-6
	if !closeTo(cost, want) {
		t.Fatalf("cost is %v, want %v", cost, want)
	}
}

func TestOpenAIStyleCachedTokensAreRead(t *testing.T) {
	usage := usageFrom(t, `{"prompt_tokens":1000,"completion_tokens":0,"prompt_tokens_details":{"cached_tokens":800}}`)

	if usage.cachedTokens() != 800 {
		t.Fatalf("read %d cached tokens", usage.cachedTokens())
	}
}

func TestCachedTokensWithoutACachePriceCostTheInputPrice(t *testing.T) {
	usage := usageFrom(t, `{"prompt_tokens":1000,"completion_tokens":0,"cached_tokens":1000}`)

	cost := costOf(usage, store.EndpointModel{InputPrice: 1e-6})

	if !closeTo(cost, 1000e-6) {
		t.Fatalf("cost is %v", cost)
	}
}

func TestTheProvidersOwnCostWins(t *testing.T) {
	usage := usageFrom(t, `{"prompt_tokens":1000,"completion_tokens":10,"cost":0.5,"prompt_cache_hit_tokens":900}`)

	if costOf(usage, deepseekFlash) != 0.5 {
		t.Fatalf("expected the reported cost")
	}
}
