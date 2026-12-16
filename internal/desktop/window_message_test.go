package desktop

import "testing"

const testKey = "0123456789abcdef"

func TestKnownWindowMessagesWithTheKeyAreUnderstood(t *testing.T) {
	cases := map[string]windowAction{
		"miko:window:" + testKey + ":minimise":        actionMinimise,
		"miko:window:" + testKey + ":toggle-maximise": actionToggleMaximise,
		"miko:window:" + testKey + ":close":           actionClose,
		"miko:window:" + testKey + ":report-state":    actionReportState,
	}
	for message, expected := range cases {
		request, ok := parseWindowMessage(message, testKey)
		if !ok || request.action != expected {
			t.Fatalf("expected %q to mean %q, got %q (%v)", message, expected, request.action, ok)
		}
	}
}

func TestSwitchingNamesWhereToGo(t *testing.T) {
	request, ok := parseWindowMessage("miko:window:"+testKey+":switch:https://miko.example.ts.net", testKey)
	if !ok || request.action != actionSwitch || request.target != "https://miko.example.ts.net" {
		t.Fatalf("expected a switch to the server, got %+v (%v)", request, ok)
	}
	for _, message := range []string{
		"miko:window:" + testKey + ":switch",
		"miko:window:" + testKey + ":switch:",
		"miko:window:" + testKey + ":forget",
	} {
		if _, ok := parseWindowMessage(message, testKey); ok {
			t.Fatalf("expected %q without a target to be ignored", message)
		}
	}
}

func TestWindowMessagesWithoutTheRightKeyAreIgnored(t *testing.T) {
	for _, message := range []string{
		"miko:window:close",
		"miko:window:wrongkey:close",
		"miko:window::close",
		"miko:window:" + testKey + ":explode",
		"miko:window:" + testKey + ":device-on",
		"miko:window:" + testKey + ":close:now",
		"wails:drag",
		"",
	} {
		if _, ok := parseWindowMessage(message, testKey); ok {
			t.Fatalf("expected %q to be ignored", message)
		}
	}
}

func TestEachLaunchGetsItsOwnWindowKey(t *testing.T) {
	first, err := newWindowKey()
	if err != nil {
		t.Fatalf("make key: %v", err)
	}
	second, _ := newWindowKey()
	if len(first) != 32 || first == second {
		t.Fatalf("expected two different 32 character keys, got %q and %q", first, second)
	}
}

func TestOnlyMikosOwnPageControlsTheWindow(t *testing.T) {
	address := "http://127.0.0.1:41977"
	if !pageOf("http://127.0.0.1:41977/bots/abc", address) {
		t.Fatal("expected miko's own page to be trusted")
	}
	for _, page := range []string{"http://127.0.0.1:9999/", "http://127.0.0.1:419770/", "https://example.com/"} {
		if pageOf(page, address) {
			t.Fatalf("expected %q to be refused", page)
		}
	}
}

func TestTheWindowScriptsAnnounceTheKeyAndTheMaximisedState(t *testing.T) {
	expectedKey := `window.dispatchEvent(new CustomEvent("miko:window-key", { detail: { key: "abc" } }));`
	if got := windowKeyScript("abc"); got != expectedKey {
		t.Fatalf("expected %s, got %s", expectedKey, got)
	}
	expectedState := `window.dispatchEvent(new CustomEvent("miko:window-state", { detail: { maximised: true } }));`
	if got := windowStateScript(true); got != expectedState {
		t.Fatalf("expected %s, got %s", expectedState, got)
	}
}
