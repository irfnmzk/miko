package bot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestASkillHeaderIsReadAndBrokenOnesAreFlagged(t *testing.T) {
	good := parseSkill("post-report", 120, "---\nname: post-report\ndescription: \"Use when the user asks for the weekly report.\"\n---\n1. Open the sheet")
	missing := parseSkill("notes", 50, "just some notes")
	badName := parseSkill("Post Report", 50, "---\nname: Post Report\ndescription: x\n---\n")
	big := parseSkill("huge", maxSkillBytes+1, "---\nname: huge\ndescription: Use when big\n---\n")

	if good.problem != "" || good.name != "post-report" || good.description != "Use when the user asks for the weekly report." {
		t.Fatalf("unexpected good skill %+v", good)
	}
	for _, broken := range []skillEntry{missing, badName, big} {
		if broken.problem == "" {
			t.Fatalf("expected %q flagged", broken.folder)
		}
	}
}

func TestTheIndexListsSkillsAndAsksToFixBrokenOnes(t *testing.T) {
	index := skillsIndex([]skillEntry{
		{folder: "post-report", name: "post-report", description: "Use when the user asks for the weekly report."},
		{folder: "notes", problem: "the header has no description"},
	})

	if !strings.Contains(index, "- post-report: Use when the user asks") || !strings.Contains(index, "- notes: BROKEN, fix it: the header has no description") {
		t.Fatalf("unexpected index:\n%s", index)
	}
	if !strings.Contains(skillsIndex(nil), "(none yet)") {
		t.Fatal("expected an empty index to say so")
	}
}

func TestTheComputerListingIsParsed(t *testing.T) {
	output := "\x1eskills/b-skill/SKILL.md\x1e40\n---\nname: b-skill\ndescription: Use when b\n---\nsteps\n\n" +
		"\x1eskills/a-skill/SKILL.md\x1e30\n---\nname: a-skill\ndescription: Use when a\n---\n"

	entries := parseSkillListing(output)

	if len(entries) != 2 || entries[0].name != "a-skill" || entries[1].description != "Use when b" {
		t.Fatalf("unexpected entries %+v", entries)
	}
}

func TestSkillsOnTheHostAreFound(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "check-disk"), 0o755)
	os.WriteFile(filepath.Join(root, "check-disk", "SKILL.md"), []byte("---\nname: check-disk\ndescription: Use when disk space is asked\n---\nRun df -h"), 0o644)

	entries := hostSkills(root)

	if len(entries) != 1 || entries[0].name != "check-disk" || entries[0].problem != "" {
		t.Fatalf("unexpected entries %+v", entries)
	}
}
