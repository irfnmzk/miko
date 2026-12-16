package section

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

type recordingPublisher struct {
	events []api.Event
}

func (publisher *recordingPublisher) PublishTo(_ string, event api.Event) {
	publisher.events = append(publisher.events, event)
}

func newService(t *testing.T) (*Service, *recordingPublisher) {
	t.Helper()
	database, err := store.Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	publisher := &recordingPublisher{}
	return NewService(Options{Store: database, Publisher: publisher}), publisher
}

func TestEveryChangeSendsTheWholeSectionList(t *testing.T) {
	service, publisher := newService(t)
	ctx := context.Background()

	created, err := service.Create(ctx, api.CreateSectionRequest{Name: " Website "})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	service.Rename(ctx, created.ID, api.UpdateSectionRequest{Name: "Site"})
	service.Delete(ctx, created.ID)

	if len(publisher.events) != 3 {
		t.Fatalf("expected three events, got %+v", publisher.events)
	}
	renamed := publisher.events[1]
	if renamed.Type != api.EventSectionsChanged || len(renamed.Sections) != 1 || renamed.Sections[0].Name != "Site" {
		t.Fatalf("unexpected rename event %+v", renamed)
	}
	if len(publisher.events[2].Sections) != 0 {
		t.Fatalf("expected no sections after delete, got %+v", publisher.events[2])
	}
}

func TestASectionNeedsAShortName(t *testing.T) {
	service, _ := newService(t)
	ctx := context.Background()

	if _, err := service.Create(ctx, api.CreateSectionRequest{Name: "  "}); err == nil {
		t.Fatal("expected an empty name to be refused")
	}
	if _, err := service.Create(ctx, api.CreateSectionRequest{Name: "This section name is far too long to fit the sidebar"}); err == nil {
		t.Fatal("expected a long name to be refused")
	}
}
