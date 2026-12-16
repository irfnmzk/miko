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
		action, _, ok := parseWindowMessage(message, testKey)
		if !ok || action != expected {
			t.Fatalf("expected %q to mean %q, got %q (%v)", message, expected, action, ok)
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
		if _, _, ok := parseWindowMessage(message, testKey); ok {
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

func TestTurningOnTheDeviceCarriesItsLink(t *testing.T) {
	action, payload, ok := parseWindowMessage("miko:window:"+testKey+":device-on:eyJ0b2tlbiI6IngifQ", testKey)

	if !ok || action != actionDeviceOn || payload != "eyJ0b2tlbiI6IngifQ" {
		t.Fatalf("expected device-on with its payload, got %q %q %v", action, payload, ok)
	}
}
