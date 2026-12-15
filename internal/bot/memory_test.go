package bot

import (
	"strings"
	"testing"
)

func TestOneCallCanMakeRoomAndAddAgainstTheFinalLimit(t *testing.T) {
	entries := []string{strings.Repeat("a", 60), "User likes tea"}

	changed, err := applyOperations(entries, []memoryOperation{
		{Action: "remove", OldText: "aaaa"},
		{Action: "add", Content: strings.Repeat("b", 70)},
	}, 100)

	if err != nil || len(changed) != 2 || changed[0] != "User likes tea" {
		t.Fatalf("expected the room made and the entry added, got %v, %v", changed, err)
	}
}

func TestAChangeOverTheLimitSavesNothingAndListsTheEntries(t *testing.T) {
	entries := []string{"User likes tea"}

	_, err := applyOperations(entries, []memoryOperation{{Action: "add", Content: strings.Repeat("b", 200)}}, 100)

	if err == nil || !strings.Contains(err.Error(), "Nothing was saved") || !strings.Contains(err.Error(), "1. User likes tea") {
		t.Fatalf("expected a refusal listing the entries, got %v", err)
	}
}

func TestPatchFindsOneEntryByLooseText(t *testing.T) {
	entries := []string{"User’s timezone is WIB", "User likes tea"}

	changed, err := applyOperations(entries, []memoryOperation{{Action: "patch", OldText: "user's  TIMEZONE", Content: "User's timezone is WITA"}}, 1000)
	_, ambiguous := applyOperations(entries, []memoryOperation{{Action: "remove", OldText: "user"}}, 1000)

	if err != nil || changed[0] != "User's timezone is WITA" {
		t.Fatalf("expected the patched entry, got %v, %v", changed, err)
	}
	if ambiguous == nil || !strings.Contains(ambiguous.Error(), "more than one") {
		t.Fatalf("expected an ambiguous match refused, got %v", ambiguous)
	}
}

func TestDuplicatesAreDropped(t *testing.T) {
	changed, _ := applyOperations([]string{"User likes tea"}, []memoryOperation{{Action: "add", Content: "user likes  tea"}}, 1000)

	if len(changed) != 1 {
		t.Fatalf("expected the duplicate dropped, got %v", changed)
	}
}

func TestOldBulletMemoryBecomesEntries(t *testing.T) {
	entries := parseEntries("- likes tea\n  every morning\n- lives in Jakarta\n")

	if len(entries) != 2 || entries[0] != "likes tea\nevery morning" || entries[1] != "lives in Jakarta" {
		t.Fatalf("unexpected entries %q", entries)
	}
	if again := parseEntries(joinEntries(entries)); len(again) != 2 {
		t.Fatalf("expected the delimiter format to round-trip, got %q", again)
	}
}
