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
	for _, rule := range []string{"browser open <url>", "browser snapshot -i", "@e1", "new snapshot after every navigation", "take control", "request_login", "request_secret", "use_secret", "sign_in", "Never ask for passwords"} {
		if !strings.Contains(block, rule) {
			t.Fatalf("expected the bot rules to mention %q", rule)
		}
	}
}

func TestTheBotIsToldToBringBackAReleasedComputerBeforeCreatingOne(t *testing.T) {
	block := sessionBlock(promptInput{Name: "Miko", Now: time.Now(), Trigger: "user"})

	if !strings.Contains(block, "If one of your computers is released, join it before creating a new one") {
		t.Fatal("expected the computer rules to prefer a released computer")
	}
}

func TestAFreshSessionHearsWhatTheBotSaidInItsGroups(t *testing.T) {
	recap := "In Broo (id g1):\n[i1] User: compare pricing\n[i2] Writer: Linear is cheaper\n"
	block := sessionBlock(promptInput{Name: "Writer", Now: time.Now(), Trigger: "user", GroupRecap: recap})

	if !strings.Contains(block, "Recent messages in your group chats") || !strings.Contains(block, "Writer: Linear is cheaper") {
		t.Fatalf("expected the group recap in the session block:\n%s", block)
	}
}

func TestTheBotIsToldTheFullPathOfItsHome(t *testing.T) {
	block := sessionBlock(promptInput{Name: "Miko", Home: "/home/miko/bots/abc/home", Now: time.Now(), Trigger: "user"})

	if !strings.Contains(block, "Your home folder is /home/miko/bots/abc/home. It is ~ in your shell") {
		t.Fatalf("expected the home path in the block, got %q", block)
	}
}
