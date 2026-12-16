package bot

import (
	"context"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func TestANewWorkspaceGetsMikoAsItsFirstBot(t *testing.T) {
	test := newFixture(t)

	created, made, err := test.bots.CreateFirst(context.Background(), api.CreateBotRequest{})
	if err != nil || !made || created.Name != firstBotName {
		t.Fatalf("expected Miko, got %+v %v %v", created, made, err)
	}
	waitIdle(t, test, created.SessionID)

	if _, again, _ := test.bots.CreateFirst(context.Background(), api.CreateBotRequest{}); again {
		t.Fatal("expected only one first bot")
	}
}

func TestDeletingEveryBotDoesNotBringMikoBack(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	if err := test.bots.Archive(context.Background(), created.ID); err != nil {
		t.Fatalf("archive: %v", err)
	}

	if _, made, _ := test.bots.CreateFirst(context.Background(), api.CreateBotRequest{}); made {
		t.Fatal("expected no first bot in a workspace that had bots")
	}
}
