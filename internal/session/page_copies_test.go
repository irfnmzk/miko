package session

import (
	"context"
	"io"
	"path/filepath"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

type offlineMachine struct{}

func (offlineMachine) ReadFile(context.Context, string) ([]byte, error) {
	return nil, harness.ErrFileNotFound
}

func (offlineMachine) WriteFile(context.Context, string, io.Reader) error { return nil }

func (offlineMachine) Start(context.Context, harness.MachineCommand) (harness.MachineProcess, error) {
	return nil, harness.ErrFileNotFound
}

func TestAPostedPageStillOpensWhenTheComputerIsGone(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	test.service.options.PagesRoot = t.TempDir()
	machine := &recordingMachine{files: map[string]string{}}
	test.service.options.BotMachine = func(string) harness.Machine { return machine }
	chat := botChat(t, test)
	machine.files[filepath.Join(chat.Cwd, "threads", "t1", "wallpaper.jpeg")] = "jpeg bytes"

	test.service.copyPages(chat.ID, pageFilesIn("Here it is.\n::miko-page{file=\"threads/t1/wallpaper.jpeg\" title=\"Wallpaper\"}\n"))
	test.service.options.BotMachine = func(string) harness.Machine { return offlineMachine{} }
	page, isBot, err := test.service.ReadBotFile(context.Background(), chat.ID, "threads/t1/wallpaper.jpeg")

	if err != nil || !isBot || string(page.Content) != "jpeg bytes" || page.Name != "wallpaper.jpeg" {
		t.Fatalf("page = %+v, bot %v, err %v", page, isBot, err)
	}
}

func TestOnlyPagePathsInsideTheChatAreKept(t *testing.T) {
	found := pageFilesIn("::miko-page{file=\"report.html\"}\n::miko-page{file=\"/etc/passwd\"}\n::miko-page{file=\"../../x.html\"}\n")
	if len(found) != 2 || found[0] != "report.html" || found[1] != "x.html" {
		t.Fatalf("found = %v", found)
	}
}
