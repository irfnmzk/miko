package home

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func savedPaths(t *testing.T, home string) string {
	t.Helper()
	manifest, err := Scan(home)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(manifest.sortedPaths(), ",")
}

func workingPaths(t *testing.T, home string) string {
	t.Helper()
	paths := []string{}
	for each := range strings.SplitSeq(savedPaths(t, home), ",") {
		if !strings.Contains(each, "/.git/") && !strings.HasPrefix(each, "repos/") {
			paths = append(paths, each)
		}
	}
	return strings.Join(paths, ",")
}

func git(t *testing.T, folder string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", folder, "-c", "user.name=a", "-c", "user.email=a@localhost"}, arguments...)...)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", arguments, err, output)
	}
}

func newRepository(t *testing.T, home string, name string, ignore string) string {
	t.Helper()
	write(t, home, name+"/.gitignore", ignore)
	folder := filepath.Join(home, filepath.FromSlash(name))
	git(t, folder, "init", "-q")
	return folder
}

func TestAHomeWithNoListSavesOnlyTheAlwaysSavedFolders(t *testing.T) {
	home := t.TempDir()
	for _, name := range []string{"skills/a/SKILL.md", "pages/report.html", "worktrees/t1/notes.md", "repos/x.txt", ".miko-history/HEAD", "scraper/main.py", "notes.md", ".npm/x", "app/skills/y", ".miko-saved"} {
		write(t, home, name, "x")
	}
	want := ".miko-history/HEAD,pages/report.html,repos/x.txt,skills/a/SKILL.md,worktrees/t1/notes.md"
	if got := savedPaths(t, home); got != want {
		t.Fatalf("without a list got %s", got)
	}
	write(t, home, AllowlistFile, "")
	if got := savedPaths(t, home); got != ".miko-history/HEAD,"+AllowlistFile+strings.TrimPrefix(want, ".miko-history/HEAD") {
		t.Fatalf("with an empty list got %s", got)
	}
}

func TestListedPathsAreSavedAndUnlistedOnesAreNot(t *testing.T) {
	home := t.TempDir()
	write(t, home, AllowlistFile, "# mine\n/data/\n!/data/raw/\nreports/*.csv\nlog[0-9].txt\n!pages/\n")
	for _, name := range []string{"data/a/b.txt", "data/raw/huge.bin", "other/data/no.txt", "reports/q1.csv", "reports/q1.txt", "deep/log1.txt", "deep/logx.txt", "data/node_modules/x.js", "pages/kept.html"} {
		write(t, home, name, "x")
	}
	if got := savedPaths(t, home); got != ".mikosync,data/a/b.txt,deep/log1.txt,pages/kept.html,reports/q1.csv" {
		t.Fatalf("got %s", got)
	}
}

func TestARepositoryFollowsItsOwnIgnoreRulesButKeepsTrackedFiles(t *testing.T) {
	home := t.TempDir()
	folder := newRepository(t, home, "worktrees/t1/shop", "dist/\n*.log\n.env\n")
	for _, name := range []string{"main.go", "dist/app.js", "tracked.log", "loose.log", ".env", "target/kept.go", "secret/key"} {
		write(t, folder, name, "x")
	}
	write(t, folder, ".git/info/exclude", "secret/\n")
	git(t, folder, "add", "-f", "tracked.log")

	want := "worktrees/t1/shop/.gitignore,worktrees/t1/shop/main.go,worktrees/t1/shop/target/kept.go,worktrees/t1/shop/tracked.log"
	if got := workingPaths(t, home); got != want {
		t.Fatalf("got %s", got)
	}
}

func TestAnExactPathWinsOverGitignoreButAPatternDoesNot(t *testing.T) {
	home := t.TempDir()
	folder := newRepository(t, home, "shop", "dist/\n.env*\n")
	write(t, folder, ".env.local", "x")
	write(t, folder, ".env.other", "x")
	write(t, folder, "dist/one.js", "x")
	write(t, folder, "dist/two.js", "x")
	write(t, home, AllowlistFile, "/shop/\nshop/.env*\n/shop/.env.local\nshop/dist/one.js\n")

	if got := workingPaths(t, home); got != ".mikosync,shop/.env.local,shop/.gitignore,shop/dist/one.js" {
		t.Fatalf("got %s", got)
	}
}

func TestAWorktreeOfABareCloneIsSavedWithItsGitDataWhole(t *testing.T) {
	home := t.TempDir()
	source := newRepository(t, t.TempDir(), "source", "*.log\n")
	git(t, source, "add", ".")
	git(t, source, "commit", "-qm", "first")
	git(t, home, "clone", "-q", "--bare", source, filepath.Join(home, "repos", "shop.git"))
	git(t, filepath.Join(home, "repos", "shop.git"), "worktree", "add", "-q", "-b", "target/fix", filepath.Join(home, "worktrees", "t1", "shop"))
	write(t, home, "worktrees/t1/shop/new.go", "x")
	write(t, home, "worktrees/t1/shop/debug.log", "x")

	if got := workingPaths(t, home); got != "worktrees/t1/shop/.git,worktrees/t1/shop/.gitignore,worktrees/t1/shop/new.go" {
		t.Fatalf("got %s", got)
	}
	if !strings.Contains(savedPaths(t, home), "repos/shop.git/refs/heads/target/fix") {
		t.Fatal("a branch named target/ must be saved")
	}
}

func TestABrokenRepositoryIsSavedWithoutItsBuildFolders(t *testing.T) {
	home := t.TempDir()
	write(t, home, "worktrees/t1/shop/.git", "gitdir: /nowhere")
	write(t, home, "worktrees/t1/shop/main.go", "x")
	write(t, home, "worktrees/t1/shop/node_modules/a/x.js", "x")

	if got := savedPaths(t, home); got != "worktrees/t1/shop/.git,worktrees/t1/shop/main.go" {
		t.Fatalf("got %s", got)
	}
}

func TestAnExactPathThroughALinkedFolderIsNotSaved(t *testing.T) {
	home, outside := t.TempDir(), t.TempDir()
	write(t, outside, "secret.txt", "x")
	os.Symlink(outside, filepath.Join(home, "linked"))
	write(t, home, AllowlistFile, "linked/secret.txt\n")

	if got := savedPaths(t, home); got != ".mikosync" {
		t.Fatalf("got %s", got)
	}
}

func TestUnsavedItemsAreListedBiggestFirstWithoutCachesOrStockFiles(t *testing.T) {
	home := t.TempDir()
	write(t, home, AllowlistFile, "/data/keep.csv\n")
	for name, size := range map[string]int{"scraper/a.py": 30, "notes.md": 5, "data/keep.csv": 1, "data/big.csv": 90, ".cache/x": 99, ".bashrc": 99, "pages/p.html": 9, "go/bin/x": 50, "empty/x": 0} {
		write(t, home, name, strings.Repeat("x", size))
	}

	items, err := unsavedItems(home)

	want := []UnsavedItem{{"go", true, 50}, {"scraper", true, 30}, {"notes.md", false, 5}}
	if err != nil || len(items) != len(want) {
		t.Fatalf("got %v, %v", items, err)
	}
	for index := range want {
		if items[index] != want[index] {
			t.Fatalf("got %v", items)
		}
	}
}
