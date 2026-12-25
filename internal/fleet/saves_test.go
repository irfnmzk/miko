package fleet

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/store"
)

type savingFixture struct {
	fixture
	state string
	clock *time.Time
}

func newSavingFixture(t *testing.T) savingFixture {
	t.Helper()
	state := t.TempDir()
	t.Setenv(fakeRuntimeVariable, state)
	test := newFixture(t, os.Args[0])
	clock := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	saving := savingFixture{fixture: test, state: state, clock: &clock}
	test.service.options.Now = func() time.Time { return *saving.clock }
	test.sizeLocal(t, 32, 65536)
	test.addMember(t, "irfan", store.RoleOwner)
	return saving
}

func (test savingFixture) addBotOn(t *testing.T, botID string, ownerID string, computerID string) {
	t.Helper()
	ctx := context.Background()
	now := time.Now()
	sessionID := "chat-" + botID
	if err := test.store.CreateSession(ctx, store.Session{ID: sessionID, Location: "bot", HarnessSessionID: "agent-" + botID, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create session: %v", err)
	}
	if err := test.store.CreateBot(ctx, store.Bot{ID: botID, OwnerID: ownerID, Name: botID, SessionID: sessionID, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("create bot: %v", err)
	}
	if computerID != "" {
		test.store.SetBotComputer(ctx, botID, computerID)
	}
}

func (test savingFixture) addLocalComputer(t *testing.T, id string, ownerID string) {
	t.Helper()
	now := time.Now()
	record := store.Computer{ID: id, OwnerID: ownerID, Name: id, MachineID: store.LocalMachineID, CPUs: 1, MemoryMB: 1024, CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateComputer(context.Background(), record); err != nil {
		t.Fatalf("create computer: %v", err)
	}
}

func (test savingFixture) containerOf(computerID string) string {
	if computerID == store.BuiltInComputerID {
		return "miko-computer-test"
	}
	return ContainerName(computerID)
}

func (test savingFixture) homeFile(computerID string, botID string, name string) string {
	return filepath.Join(test.state, test.containerOf(computerID), "box", "home", "miko", "bots", botID, "home", filepath.FromSlash(name))
}

func (test savingFixture) writeHome(t *testing.T, computerID string, botID string, name string, content string) {
	t.Helper()
	target := test.homeFile(computerID, botID, name)
	os.MkdirAll(filepath.Dir(target), 0o755)
	if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (test savingFixture) readHome(computerID string, botID string, name string) string {
	content, _ := os.ReadFile(test.homeFile(computerID, botID, name))
	return string(content)
}

func (test savingFixture) saved(botID string, name string) string {
	content, _ := os.ReadFile(filepath.Join(test.service.SavedFolder(botID), filepath.FromSlash(name)))
	return string(content)
}

func (test savingFixture) work(t *testing.T, botID string) {
	t.Helper()
	process, err := test.service.ForBot(botID).Start(context.Background(), harness.MachineCommand{Line: "make", Directory: filepath.Join(test.home, "bots", botID, "home")})
	if err != nil {
		t.Fatalf("run a command: %v", err)
	}
	<-process.Done()
}

func (test savingFixture) later(duration time.Duration) {
	*test.clock = test.clock.Add(duration)
}

func (test savingFixture) callsWith(word string) int {
	content, _ := os.ReadFile(filepath.Join(test.state, "calls"))
	return strings.Count(string(content), word)
}

func TestAFileWrittenInATurnIsSavedAfterFiveQuietMinutesAndNotBefore(t *testing.T) {
	test := newSavingFixture(t)
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	test.work(t, "bot1")
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/notes.md", "draft")

	test.later(4 * time.Minute)
	test.service.SaveQuietBots(context.Background())
	early := test.saved("bot1", "pages/notes.md")
	test.later(2 * time.Minute)
	test.service.SaveQuietBots(context.Background())

	if early != "" || test.saved("bot1", "pages/notes.md") != "draft" {
		t.Fatalf("expected the file saved only after 5 quiet minutes, got %q then %q", early, test.saved("bot1", "pages/notes.md"))
	}
	record, _ := test.store.BotSave(context.Background(), "bot1")
	if record.SaveNumber != 1 || record.Files != 1 || test.readHome(store.BuiltInComputerID, "bot1", ".miko-saved") != "1\n" {
		t.Fatalf("expected save 1 recorded and marked, got %+v", record)
	}
}

func TestABotThatRanNoCommandAndWroteNoFileIsNotSaved(t *testing.T) {
	test := newSavingFixture(t)
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)

	test.later(time.Hour)
	test.service.SaveQuietBots(context.Background())

	if test.callsWith("miko-save /") != 0 {
		t.Fatal("expected no save for a bot that did nothing")
	}
}

func TestAThousandSmallFilesAreSavedInOneExec(t *testing.T) {
	test := newSavingFixture(t)
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	for index := 0; index < 1000; index++ {
		test.writeHome(t, store.BuiltInComputerID, "bot1", fmt.Sprintf("pages/notes/%04d.md", index), "x")
	}

	if err := test.service.SaveBot(context.Background(), "bot1"); err != nil {
		t.Fatalf("save: %v", err)
	}

	if test.callsWith("miko-save /") != 1 || test.saved("bot1", "pages/notes/0999.md") != "x" {
		t.Fatalf("expected one save exec for 1000 files, got %d", test.callsWith("miko-save /"))
	}
}

func TestShutdownAndIdleStopSaveDirtyBotsFirst(t *testing.T) {
	test := newSavingFixture(t)
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	test.addBotOn(t, "bot2", "irfan", store.BuiltInComputerID)
	test.work(t, "bot1")
	test.work(t, "bot2")
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/a.txt", "one")
	test.writeHome(t, store.BuiltInComputerID, "bot2", "pages/b.txt", "two")

	stopAllowed := test.service.saveDirtyOn(context.Background(), store.BuiltInComputerID)
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/a.txt", "one more")
	test.work(t, "bot1")
	shutdown := test.service.SaveDirtyBots(context.Background())

	if !stopAllowed || test.saved("bot2", "pages/b.txt") != "two" {
		t.Fatal("expected the idle stop to save both bots first")
	}
	if shutdown != nil || test.saved("bot1", "pages/a.txt") != "one more" {
		t.Fatalf("expected shutdown to save the newest change, got %v", shutdown)
	}
}

func TestReleasingSavesFirstAndKeepsTheVolume(t *testing.T) {
	test := newSavingFixture(t)
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/work.txt", "unpushed")

	if err := test.service.Release(context.Background(), "bot1"); err != nil {
		t.Fatalf("release: %v", err)
	}

	if test.saved("bot1", "pages/work.txt") != "unpushed" || test.callsWith("volume rm") != 0 {
		t.Fatal("expected the home saved and the volume kept")
	}
}

func TestAFreshComputerGetsTheHomeBackBeforeTheBotWorks(t *testing.T) {
	test := newSavingFixture(t)
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/work.txt", "kept")
	test.service.SaveBot(context.Background(), "bot1")
	os.RemoveAll(filepath.Join(test.state, test.containerOf(store.BuiltInComputerID), "box"))
	test.service.forgetRestored("bot1")

	test.work(t, "bot1")

	if test.readHome(store.BuiltInComputerID, "bot1", "pages/work.txt") != "kept" || test.readHome(store.BuiltInComputerID, "bot1", ".miko-saved") != "1\n" {
		t.Fatal("expected the home restored with its marker before the command")
	}
}

func TestAComputerWithTheSameMarkerIsLeftAloneAndAStaleOneIsReplaced(t *testing.T) {
	test := newSavingFixture(t)
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/work.txt", "v1")
	test.service.SaveBot(context.Background(), "bot1")
	test.service.forgetRestored("bot1")
	test.work(t, "bot1")
	untouched := test.callsWith("miko-import")

	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/work.txt", "stale")
	test.writeHome(t, store.BuiltInComputerID, "bot1", ".miko-saved", "0")
	test.service.forgetRestored("bot1")
	test.work(t, "bot1")

	if untouched != 0 {
		t.Fatal("a computer with the same marker must not be restored")
	}
	if test.readHome(store.BuiltInComputerID, "bot1", "pages/work.txt") != "v1" {
		t.Fatalf("expected the stale home replaced, got %q", test.readHome(store.BuiltInComputerID, "bot1", "pages/work.txt"))
	}
}

func TestASaveNeverRunsOnAComputerThatWasNotRestored(t *testing.T) {
	test := newSavingFixture(t)
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/work.txt", "precious")
	test.service.SaveBot(context.Background(), "bot1")
	os.RemoveAll(filepath.Join(test.state, test.containerOf(store.BuiltInComputerID), "box"))
	test.service.forgetRestored("bot1")

	test.service.SaveBot(context.Background(), "bot1")

	if test.saved("bot1", "pages/work.txt") != "precious" {
		t.Fatal("an empty fresh home must be restored, not saved over the backup")
	}
}

func TestMovingSavesOnTheOldComputerAndRestoresOnTheNewOne(t *testing.T) {
	test := newSavingFixture(t)
	test.addLocalComputer(t, "second", "irfan")
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/repo/.git/HEAD", "ref: main")

	err := test.service.MoveAndWait(context.Background(), "bot1", "second", func(string) {})

	if err != nil || test.readHome("second", "bot1", "pages/repo/.git/HEAD") != "ref: main" {
		t.Fatalf("expected the home on the new computer, got %v", err)
	}
}

func TestAMoveRestoresTheLastSaveWhenTheOldComputerIsGone(t *testing.T) {
	test := newSavingFixture(t)
	laptop := test.addUnreachableComputer(t)
	test.addLocalComputer(t, "second", "irfan")
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/work.txt", "saved before")
	test.service.SaveBot(context.Background(), "bot1")
	test.store.SetBotComputer(context.Background(), "bot1", laptop)

	test.service.Move(context.Background(), "bot1", "second")
	finished := waitForMove(t, test.service, "bot1")

	if finished != nil || test.readHome("second", "bot1", "pages/work.txt") != "saved before" {
		t.Fatalf("expected the last save restored, got %+v", finished)
	}
}

func TestOverTheStorageLimitSavingStopsButTheOwnerHasNoLimit(t *testing.T) {
	test := newSavingFixture(t)
	test.addMember(t, "rina", store.RoleMember)
	test.store.SetMemberLimits(context.Background(), "rina", store.MemberLimits{BotLimit: 5, CPULimit: 2, MemoryLimitMB: 4096, ComputerLimit: 1, StorageLimitMB: 1}, time.Now())
	test.addBotOn(t, "scout", "rina", store.BuiltInComputerID)
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	big := strings.Repeat("x", 2<<20)
	test.writeHome(t, store.BuiltInComputerID, "scout", "pages/big.bin", big)
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/big.bin", big)

	memberErr := test.service.SaveBot(context.Background(), "scout")
	ownerErr := test.service.SaveBot(context.Background(), "bot1")
	record, _ := test.store.BotSave(context.Background(), "scout")
	use, _ := test.service.StorageOf(context.Background(), "rina")

	if !errors.Is(memberErr, errOverStorage) || record.Error != "Not saved: over the storage limit" || record.SaveNumber != 0 {
		t.Fatalf("expected Rina's save refused, got %v and %+v", memberErr, record)
	}
	if ownerErr != nil || test.saved("bot1", "pages/big.bin") != big {
		t.Fatalf("expected the owner's save without a limit, got %v", ownerErr)
	}
	if !strings.HasPrefix(use.Line(), "Home: 0 B of 1 MB saved for all your bots.") {
		t.Fatalf("unexpected gauge %q", use.Line())
	}
}

func TestDeletingAComputerRemovesItsVolume(t *testing.T) {
	test := newSavingFixture(t)
	owner := test.addMember(t, "boss", store.RoleOwner)
	test.addLocalComputer(t, "spare", "boss")

	if err := test.service.DeleteComputer(owner, "spare", DeleteOptions{}); err != nil {
		t.Fatalf("delete: %v", err)
	}

	if test.callsWith("volume rm --force miko-computer-spare-home") != 1 {
		t.Fatal("expected the volume removed with the computer")
	}
}

func TestTheBotHearsWhatIsNotKeptUntilItMoves(t *testing.T) {
	test := newSavingFixture(t)
	test.addLocalComputer(t, "second", "irfan")
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/report.html", "kept")
	test.writeHome(t, store.BuiltInComputerID, "bot1", "scraper/main.py", strings.Repeat("x", 12<<20))

	err := test.service.CheckUnsaved(context.Background(), "bot1")
	line := test.service.UnsavedLine("bot1")
	moveErr := test.service.MoveAndWait(context.Background(), "bot1", "second", func(string) {})

	if err != nil || !strings.HasPrefix(line, "Not kept: `~/scraper/` (12 MB).") {
		t.Fatalf("unexpected line %q, %v", line, err)
	}
	if moveErr != nil || test.service.UnsavedLine("bot1") != "" || test.readHome("second", "bot1", "scraper/main.py") != "" {
		t.Fatalf("expected the unlisted folder left behind and forgotten, got %v", moveErr)
	}
}

func TestAMoveTellsHowMuchOfTheHomeIsCopied(t *testing.T) {
	test := newSavingFixture(t)
	test.addLocalComputer(t, "second", "irfan")
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/big.bin", strings.Repeat("x", 3<<20))
	steps := []string{}

	err := test.service.MoveAndWait(context.Background(), "bot1", "second", func(step string) { steps = append(steps, step) })

	finished := 0
	for _, step := range steps {
		if step == "Copying the home folder: 3 MB of 3 MB" {
			finished++
		}
	}
	if err != nil || finished != 2 {
		t.Fatalf("expected the save and the restore to report 3 MB of 3 MB, got %v, %v", steps, err)
	}
}

func TestARestoreOutsideAMoveShowsItsProgressAndClearsIt(t *testing.T) {
	test := newSavingFixture(t)
	test.addBotOn(t, "bot1", "irfan", store.BuiltInComputerID)
	test.writeHome(t, store.BuiltInComputerID, "bot1", "pages/big.bin", strings.Repeat("x", 3<<20))
	test.service.SaveBot(context.Background(), "bot1")
	os.RemoveAll(filepath.Join(test.state, test.containerOf(store.BuiltInComputerID), "box"))
	test.service.forgetRestored("bot1")
	steps := []string{}
	test.service.SetBotHooks(nil, func(_ context.Context, botID string) { steps = append(steps, test.service.RestoreStep(botID)) })

	test.work(t, "bot1")

	if !strings.Contains(strings.Join(steps, "|"), "Copying the home folder: 3 MB of 3 MB…") || steps[len(steps)-1] != "" {
		t.Fatalf("expected the progress shown and cleared, got %v", steps)
	}
}
