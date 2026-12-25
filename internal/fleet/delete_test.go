package fleet

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

func TestDeletingYourOwnComputerSavesItsBotsAndTakesThemOff(t *testing.T) {
	test := newSavingFixture(t)
	rina := test.addMember(t, "rina", store.RoleMember)
	test.addLocalComputer(t, "spare", "rina")
	test.addBotOn(t, "scout", "rina", "spare")
	test.writeHome(t, "spare", "scout", "pages/notes.md", "unpushed")

	if err := test.service.DeleteComputer(rina, "spare", DeleteOptions{}); err != nil {
		t.Fatalf("delete: %v", err)
	}

	computerID, _ := test.store.BotComputer(context.Background(), "scout")
	if computerID != "" {
		t.Fatalf("expected the bot to have no computer, got %q", computerID)
	}
	if test.saved("scout", "pages/notes.md") != "unpushed" {
		t.Fatal("expected the bot's files saved before the computer went")
	}
}

func TestDeletingAComputerWhoseContainerIsGoneBringsItBackToSaveTheBots(t *testing.T) {
	test := newSavingFixture(t)
	owner := test.addMember(t, "boss", store.RoleOwner)
	test.addLocalComputer(t, "spare", "boss")
	test.addBotOn(t, "scout", "boss", "spare")
	if err := test.service.SaveBot(context.Background(), "scout"); err != nil {
		t.Fatalf("first save: %v", err)
	}
	test.writeHome(t, "spare", "scout", "pages/notes.md", "unpushed")
	container := test.containerOf("spare")
	os.Remove(filepath.Join(test.state, container+".container"))
	os.WriteFile(filepath.Join(test.state, container+".gone"), nil, 0o600)

	if err := test.service.DeleteComputer(owner, "spare", DeleteOptions{}); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if test.saved("scout", "pages/notes.md") != "unpushed" {
		t.Fatal("expected the container brought back and the bot's files saved")
	}
}

func TestDeletingAComputerWithAWorkingBotAsksToStopItFirst(t *testing.T) {
	test := newSavingFixture(t)
	owner := test.addMember(t, "boss", store.RoleOwner)
	test.addLocalComputer(t, "spare", "boss")
	test.addBotOn(t, "scout", "boss", "spare")
	var working atomic.Bool
	working.Store(true)
	test.service.SetBotHooks(func(context.Context, string) bool { return working.Load() }, nil)
	test.service.SetBotStopper(func(context.Context, string) error {
		working.Store(false)
		return nil
	})

	refused := test.service.DeleteComputer(owner, "spare", DeleteOptions{})
	stillWorking := working.Load()
	stopped := test.service.DeleteComputer(owner, "spare", DeleteOptions{StopBots: true})

	if problem.Code(refused) != string(api.ErrorBotsWorking) || !stillWorking {
		t.Fatalf("expected the delete to ask before stopping the bot, got %v", refused)
	}
	if stopped != nil || working.Load() {
		t.Fatalf("expected the bot stopped and the computer deleted, got %v", stopped)
	}
}

func TestAnUnreachableComputerIsDeletedOnlyWhenForced(t *testing.T) {
	test := newFixture(t, "true")
	laptop := test.addUnreachableComputer(t)
	test.addBot(t, "bot1")
	test.store.SetBotComputer(context.Background(), "bot1", laptop)

	refused := test.service.DeleteComputer(context.Background(), laptop, DeleteOptions{})
	forced := test.service.DeleteComputer(context.Background(), laptop, DeleteOptions{Force: true})

	if problem.Code(refused) != string(api.ErrorNeedsForce) {
		t.Fatalf("expected the delete to ask before losing unsaved files, got %v", refused)
	}
	if forced != nil {
		t.Fatalf("expected a forced delete to go through, got %v", forced)
	}
	computerID, _ := test.store.BotComputer(context.Background(), "bot1")
	if computerID != "" {
		t.Fatalf("expected the bot to have no computer, got %q", computerID)
	}
}
