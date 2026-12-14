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

func TestSessionBlockTellsTheBotHowToUseItsBrowserAndLogins(t *testing.T) {
	block := sessionBlock(promptInput{Name: "Miko", Now: time.Now(), Trigger: "user"})
	for _, rule := range []string{"browser open <url>", "browser snapshot -i", "@e1", "new snapshot after every navigation", "take control", "gh auth login --web", "Never ask for passwords"} {
		if !strings.Contains(block, rule) {
			t.Fatalf("expected the bot rules to mention %q", rule)
		}
	}
}
