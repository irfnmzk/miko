package pcbrowser

import (
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func TestTheAddressBarTurnsWhatWasTypedIntoAnAddress(t *testing.T) {
	for typed, want := range map[string]string{
		"example.com":             "https://example.com",
		"http://localhost:3000":   "http://localhost:3000",
		"about:blank":             "about:blank",
		"cheap flights to tokyo":  "https://duckduckgo.com/?q=cheap+flights+to+tokyo",
		"  ":                      "about:blank",
		"https://a.example/x?y=1": "https://a.example/x?y=1",
	} {
		if got := Address(typed); got != want {
			t.Errorf("Address(%q) = %q, want %q", typed, got, want)
		}
	}
}

func TestATypedLetterReachesThePageAsTextWithItsKeyCode(t *testing.T) {
	event := keyEvent(api.BrowserInput{Type: api.BrowserInputKey, Event: "keyDown", Key: "a", Code: "KeyA", Text: "a"})
	if event["type"] != "keyDown" || event["text"] != "a" || event["windowsVirtualKeyCode"] != 65 {
		t.Fatalf("event = %v", event)
	}
}

func TestEnterIsSentAsARawKeyWithItsKeyCode(t *testing.T) {
	event := keyEvent(api.BrowserInput{Type: api.BrowserInputKey, Event: "keyDown", Key: "Enter", Code: "Enter"})
	if event["type"] != "rawKeyDown" || event["windowsVirtualKeyCode"] != 13 {
		t.Fatalf("event = %v", event)
	}
}

func TestScreenActionsBecomePageInput(t *testing.T) {
	click, err := actionCalls([]string{"click", "100", "200", "1", "2"})
	if err != nil || len(click) != 5 || click[1].params["type"] != "mousePressed" || click[4].params["clickCount"] != 2 {
		t.Fatalf("double click = %+v, %v", click, err)
	}
	scroll, err := actionCalls([]string{"scroll", "10", "10", "5", "3"})
	if err != nil || scroll[0].params["deltaY"] != 300.0 {
		t.Fatalf("scroll = %+v, %v", scroll, err)
	}
	keys, err := actionCalls([]string{"key", "ctrl+l"})
	if err != nil || keys[0].params["modifiers"] != 2 || keys[0].params["type"] != "rawKeyDown" {
		t.Fatalf("keys = %+v, %v", keys, err)
	}
	enter, _ := actionCalls([]string{"key", "Return"})
	if enter[0].params["key"] != "Enter" {
		t.Fatalf("return = %+v", enter)
	}
}
