package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

func TestItemPageLimitDefaultsAndBounds(t *testing.T) {
	tests := []struct {
		name  string
		input string
		limit int
		valid bool
	}{
		{name: "default", input: "", limit: itemPageSize, valid: true},
		{name: "minimum", input: "1", limit: 1, valid: true},
		{name: "maximum", input: "500", limit: maximumItemPageSize, valid: true},
		{name: "zero", input: "0", valid: false},
		{name: "too large", input: "501", valid: false},
		{name: "word", input: "many", valid: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			limit, valid := itemPageLimit(test.input)
			if limit != test.limit || valid != test.valid {
				t.Fatalf("itemPageLimit(%q) = (%d, %t), want (%d, %t)", test.input, limit, valid, test.limit, test.valid)
			}
		})
	}
}

func TestItemsWithoutPagingKeepTheLegacyArrayResponse(t *testing.T) {
	server := itemTestServer(t)
	request := httptest.NewRequest(http.MethodGet, "/api/sessions/chat/items", nil)
	request.SetPathValue("id", "chat")
	recorder := httptest.NewRecorder()
	server.listItems(recorder, request)

	var items []api.Item
	if err := json.Unmarshal(recorder.Body.Bytes(), &items); err != nil {
		t.Fatalf("decode legacy items: %v", err)
	}
	if recorder.Code != http.StatusOK || len(items) != 2 {
		t.Fatalf("unexpected legacy response %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestItemsWithPagingReturnPageMetadata(t *testing.T) {
	server := itemTestServer(t)
	request := httptest.NewRequest(http.MethodGet, "/api/sessions/chat/items?limit=1", nil)
	request.SetPathValue("id", "chat")
	recorder := httptest.NewRecorder()
	server.listItems(recorder, request)

	var page api.ItemPage
	if err := json.Unmarshal(recorder.Body.Bytes(), &page); err != nil {
		t.Fatalf("decode item page: %v", err)
	}
	if recorder.Code != http.StatusOK || len(page.Items) != 1 || !page.HasOlder || page.HasNewer {
		t.Fatalf("unexpected page response %d %+v", recorder.Code, page)
	}
}

func TestItemPagingRejectsMultipleCursors(t *testing.T) {
	server := itemTestServer(t)
	request := httptest.NewRequest(http.MethodGet, "/api/sessions/chat/items?before=first&after=second&limit=1", nil)
	request.SetPathValue("id", "chat")
	recorder := httptest.NewRecorder()
	server.listItems(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request, got %d %s", recorder.Code, recorder.Body.String())
	}
}

func itemTestServer(t *testing.T) *Server {
	t.Helper()
	database, err := store.Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	ctx := context.Background()
	moment := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	if err := database.CreateSession(ctx, store.Session{ID: "chat", Location: "bot", Cwd: "/tmp", CreatedAt: moment, UpdatedAt: moment}); err != nil {
		t.Fatalf("create session: %v", err)
	}
	for _, id := range []string{"first", "second"} {
		if err := database.AddItem(ctx, store.Item{ID: id, SessionID: "chat", Kind: store.ItemMessage, CreatedAt: moment, UpdatedAt: moment}); err != nil {
			t.Fatalf("add item: %v", err)
		}
	}
	return &Server{sessions: session.NewService(session.Options{Store: database})}
}
