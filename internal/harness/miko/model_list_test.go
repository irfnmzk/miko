package miko

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOpenRouterModelsKeepPriceContextAndToolSupport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "Bearer sk" || request.URL.Path != "/v1/models" {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		fmt.Fprint(writer, `{"data":[
			{"id":"anthropic/claude","name":"Claude","context_length":200000,"supported_parameters":["tools","reasoning"],
			 "pricing":{"prompt":"0.000003","completion":"0.000015","input_cache_read":"0.0000003"},"architecture":{"input_modalities":["text","image"]}},
			{"id":"acme/chat","name":"Chat only","supported_parameters":["temperature"]}
		]}`)
	}))
	defer server.Close()

	models, err := ListModels(context.Background(), server.URL+"/v1", "sk")

	if err != nil || len(models) != 2 {
		t.Fatalf("got %d models, %v", len(models), err)
	}
	claude := models[0]
	if claude.Vendor != "anthropic" || claude.ContextLength != 200000 || !claude.Tools || !claude.Images || claude.OutputPrice != 0.000015 || claude.CacheReadPrice != 0.0000003 {
		t.Fatalf("unexpected model %+v", claude)
	}
	if len(claude.ReasoningLevels) != 3 || !claude.ReasoningToggle || len(models[1].ReasoningLevels) != 0 {
		t.Fatalf("reasoning support was not read: %+v", models)
	}
	if models[1].Tools {
		t.Fatalf("a model without tool support was marked as having it")
	}
}

func TestModelsFromAPlainServerAreAssumedToSupportTools(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(writer, `{"data":[{"id":"llama3.3"}]}`)
	}))
	defer server.Close()

	models, _ := ListModels(context.Background(), server.URL, "")

	if len(models) != 1 || models[0].Name != "llama3.3" || !models[0].Tools {
		t.Fatalf("unexpected models %+v", models)
	}
}

func TestAWrongKeyIsReportedWithTheStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(writer, `{"error":{"message":"No auth credentials found"}}`)
	}))
	defer server.Close()

	_, err := ListModels(context.Background(), server.URL, "bad")

	if err == nil || err.Error() != "endpoint answered 401: No auth credentials found" {
		t.Fatalf("unexpected error %v", err)
	}
}
