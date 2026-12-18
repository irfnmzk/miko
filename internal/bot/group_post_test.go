package bot

import (
	"strings"
	"testing"
)

func TestAGroupPostIsShortAndKeepsPagesAndTaskFilesInTheTask(t *testing.T) {
	if err := checkGroupPost("Done: three picks, details in [Phones](task:ab12cd34).", nil); err != nil {
		t.Fatalf("expected a short post with a task link to pass, got %v", err)
	}
	if err := checkGroupPost("Here is the report.\n::miko-page{file=\"report.html\"}", nil); err != errPageInGroup {
		t.Fatalf("expected a page refused, got %v", err)
	}
	if err := checkGroupPost("Done, see [Game](task:ab12cd34).", []string{"game.html"}); err != errTaskFilesInGroup {
		t.Fatalf("expected a task's files refused, got %v", err)
	}
	if err := checkGroupPost("Here is the photo you asked for.", []string{"cat.png"}); err != nil {
		t.Fatalf("expected a file without a task link to pass, got %v", err)
	}
	if err := checkGroupPost(strings.Repeat("a", 401), nil); err == nil || !strings.Contains(err.Error(), "at most 400") {
		t.Fatalf("expected a long post refused, got %v", err)
	}
}
