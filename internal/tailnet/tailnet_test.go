package tailnet

import (
	"errors"
	"testing"
)

const runningStatus = `{
  "BackendState": "Running",
  "CurrentTailnet": {"MagicDNSEnabled": true},
  "Self": {"DNSName": "Fedora.fin-dace.ts.net.", "TailscaleIPs": ["fd7a:115c:a1e0::6239:161e", "100.118.22.29"]}
}`

func TestARunningNodeWithMagicDNSIsReadyWithItsNameAndIPv4(t *testing.T) {
	node := nodeOf([]byte(runningStatus))
	if node != (Node{State: Ready, IPv4: "100.118.22.29", Name: "fedora.fin-dace.ts.net"}) {
		t.Fatalf("node = %+v", node)
	}
}

func TestANodeWithoutMagicDNSKeepsItsAddressButIsNotReady(t *testing.T) {
	node := nodeOf([]byte(`{"BackendState": "Running", "CurrentTailnet": {"MagicDNSEnabled": false}, "Self": {"DNSName": "", "TailscaleIPs": ["100.1.2.3"]}}`))
	if node != (Node{State: NoMagicDNS, IPv4: "100.1.2.3"}) {
		t.Fatalf("node = %+v", node)
	}
}

func TestASignedOutNodeIsStopped(t *testing.T) {
	node := nodeOf([]byte(`{"BackendState": "NeedsLogin", "Self": {"TailscaleIPs": []}}`))
	if node.State != Stopped {
		t.Fatalf("state = %s", node.State)
	}
}

func TestUnreadableStatusIsStopped(t *testing.T) {
	if nodeOf([]byte("not json")).State != Stopped {
		t.Fatal("unreadable status was not stopped")
	}
}

func TestTheCommandIsFoundOutsideThePathWhenTheAppInstalledItThere(t *testing.T) {
	lookPath := func(name string) (string, error) {
		if name == fallbackCommands[0] {
			return name, nil
		}
		return "", errors.New("not found")
	}
	path, found := findCommand(lookPath)
	if !found || path != fallbackCommands[0] {
		t.Fatalf("path = %q, found = %v", path, found)
	}
}

func TestNoCommandMeansTailscaleIsMissing(t *testing.T) {
	if _, found := findCommand(func(string) (string, error) { return "", errors.New("not found") }); found {
		t.Fatal("found a command that isn't there")
	}
}
