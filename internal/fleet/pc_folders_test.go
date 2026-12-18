package fleet

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/irfnmzk/miko/internal/store"
)

func TestABotsFolderIsItsNameWithoutCharactersWindowsRefuses(t *testing.T) {
	for name, want := range map[string]string{
		"Miko":             "Miko",
		`Re: "Q3" / plan?`: "Re Q3 plan",
		"  ...  ":          "Bot",
		"con":              "con bot",
		"Ayu.":             "Ayu",
	} {
		if got := folderNameOf(name); got != want {
			t.Errorf("%q: got %q, want %q", name, got, want)
		}
	}
}

func TestATakenFolderNameGetsTheNextNumber(t *testing.T) {
	onDisk := map[string]bool{"Miko 2": true}
	name, err := freeFolderName("Miko", []string{"miko"}, func(candidate string) (bool, error) { return onDisk[candidate], nil })
	if err != nil || name != "Miko 3" {
		t.Fatalf("name %q, err %v", name, err)
	}
}

func TestTwoBotsWithTheSameNameGetTwoFoldersAndKeepThem(t *testing.T) {
	test, mikoFolder := newPCFixture(t)
	ctx := context.Background()
	test.addBot(t, "first")
	test.addBot(t, "second")
	for _, botID := range []string{"first", "second"} {
		record, _ := test.store.Bot(ctx, botID)
		record.Name = "Miko"
		test.store.UpdateBot(ctx, record)
	}
	os.MkdirAll(filepath.Join(mikoFolder, "Miko"), 0o755)
	test.service.MoveAndWait(ctx, "first", store.ThisPCID, func(string) {})
	test.service.MoveAndWait(ctx, "second", store.ThisPCID, func(string) {})

	first, _ := test.service.PCHome(ctx, "first")
	second, _ := test.service.PCHome(ctx, "second")
	record, _ := test.store.Bot(ctx, "first")
	record.Name = "Renamed"
	test.store.UpdateBot(ctx, record)
	test.service.forget(store.ThisPCID)
	afterRename, _ := test.service.PCHome(ctx, "first")

	if first != filepath.Join(mikoFolder, "Miko 2") || second != filepath.Join(mikoFolder, "Miko 3") || afterRename != first {
		t.Fatalf("first %q, second %q, after rename %q", first, second, afterRename)
	}
}
