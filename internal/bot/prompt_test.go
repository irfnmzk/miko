package bot

import (
	"strings"
	"testing"
	"time"
)

func TestSessionBlockTellsTheBotHowToShowAPage(t *testing.T) {
	block := sessionBlock(promptInput{Name: "Miko", Now: time.Now(), Trigger: "user"})
	for _, rule := range []string{`::miko-page{file="`, "under 512 KB", "var(--background, #fff)", "100vh", "update the same file"} {
		if !strings.Contains(block, rule) {
			t.Fatalf("expected the page rules to mention %q", rule)
		}
	}
}
