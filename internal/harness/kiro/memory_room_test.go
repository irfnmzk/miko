package kiro

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const megabyte = 1 << 20

func writeMemoryFiles(t *testing.T, root string, limit string, current int64, inactiveFile int64) {
	t.Helper()
	files := map[string]string{
		"memory.max":     limit,
		"memory.current": strconv.FormatInt(current, 10),
		"memory.stat":    "anon 1\ninactive_file " + strconv.FormatInt(inactiveFile, 10) + "\nactive_file 2\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMemoryInUseLeavesOutFilesTheKernelCanDrop(t *testing.T) {
	root := t.TempDir()
	writeMemoryFiles(t, root, strconv.Itoa(2500*megabyte), 2000*megabyte, 300*megabyte)

	use, known := readMemoryUse(root)

	if !known || use.roomLeft() != 800*megabyte {
		t.Fatalf("expected 800 MB left, got %d MB (known %v)", use.roomLeft()/megabyte, known)
	}
}

func TestAContainerWithoutAMemoryLimitNeverMakesRoom(t *testing.T) {
	root := t.TempDir()
	writeMemoryFiles(t, root, "max", 2000*megabyte, 0)

	if _, known := readMemoryUse(root); known {
		t.Fatal("expected no budget without a limit")
	}
}

func startTwoAccountPool(t *testing.T, memoryRoot string) (*Pool, *Kiro, *Kiro) {
	t.Helper()
	t.Setenv(fakeAgentVariable, "1")
	pool := NewPool(PoolOptions{
		Agent:      Options{Command: os.Args[0], Arguments: []string{}, Logs: &lockedBuffer{}},
		DataRoot:   t.TempDir(),
		Accounts:   (&fakeAccounts{}).accounts(),
		MemoryRoot: memoryRoot,
	})
	t.Cleanup(func() { pool.Close(context.Background()) })
	first := pool.agentFor(harness.Credential{AccountID: "team-01", Key: "key-01"})
	second := pool.agentFor(harness.Credential{AccountID: "team-02", Key: "key-02"})
	return pool, first, second
}

func (kiro *Kiro) running() bool {
	kiro.starting.Lock()
	defer kiro.starting.Unlock()
	return kiro.process != nil && !hasExited(kiro.process)
}

func (kiro *Kiro) leaveIdleSince(moment time.Time) {
	kiro.activity.mutex.Lock()
	defer kiro.activity.mutex.Unlock()
	kiro.activity.lastUsed = moment
}

func TestStartingAKiroWhenMemoryIsTightStopsTheOneIdleLongest(t *testing.T) {
	memoryRoot := t.TempDir()
	writeMemoryFiles(t, memoryRoot, strconv.Itoa(2500*megabyte), 2000*megabyte, 0)
	_, first, second := startTwoAccountPool(t, memoryRoot)
	ctx := context.Background()
	if _, err := first.connection(ctx); err != nil {
		t.Fatalf("start the first kiro: %v", err)
	}
	first.leaveIdleSince(time.Now().Add(-time.Hour))

	if _, err := second.connection(ctx); err != nil {
		t.Fatalf("start the second kiro: %v", err)
	}

	if first.running() {
		t.Fatal("expected the idle kiro to be stopped to make room")
	}
	if !second.running() {
		t.Fatal("expected the new kiro to start")
	}
}

func TestStartingAKiroWithRoomToSpareKeepsTheOthersRunning(t *testing.T) {
	memoryRoot := t.TempDir()
	writeMemoryFiles(t, memoryRoot, strconv.Itoa(2500*megabyte), 1000*megabyte, 0)
	_, first, second := startTwoAccountPool(t, memoryRoot)
	ctx := context.Background()
	first.connection(ctx)
	first.leaveIdleSince(time.Now().Add(-time.Hour))

	second.connection(ctx)

	if !first.running() {
		t.Fatal("expected the idle kiro to keep running while there is room")
	}
}

func TestAKiroUsedMomentsAgoIsNotStoppedToMakeRoom(t *testing.T) {
	memoryRoot := t.TempDir()
	writeMemoryFiles(t, memoryRoot, strconv.Itoa(2500*megabyte), 2000*megabyte, 0)
	_, first, second := startTwoAccountPool(t, memoryRoot)
	ctx := context.Background()
	first.connection(ctx)

	second.connection(ctx)

	if !first.running() {
		t.Fatal("expected a kiro used moments ago to keep running")
	}
}
