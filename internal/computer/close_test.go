package computer

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func newTunnelComputer(t *testing.T, dials *atomic.Int32) *Computer {
	t.Helper()
	hostKey := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(newSigner(t).PublicKey())))
	target := SSHTarget{Host: "sandbox", User: "miko", HostKey: hostKey, Signer: newSigner(t), Dial: func(context.Context) (net.Conn, error) {
		dials.Add(1)
		return nil, errors.New("no tunnel")
	}}
	options := testOptions()
	options.SSH = &target
	options.Standalone = true
	return New(options)
}

func TestAClosedComputerNeverDialsAgain(t *testing.T) {
	var dials atomic.Int32
	computer := newTunnelComputer(t, &dials)
	computer.Close()

	err := computer.Ensure(context.Background())

	if err == nil || dials.Load() != 0 {
		t.Fatalf("expected the closed computer to refuse without dialing, got %v after %d dials", err, dials.Load())
	}
}

func TestAClosedComputerStopsWatchingItsDesktops(t *testing.T) {
	var dials atomic.Int32
	computer := newTunnelComputer(t, &dials)
	watching := make(chan struct{})
	go func() {
		computer.WatchDesktops(context.Background())
		close(watching)
	}()

	computer.Close()

	select {
	case <-watching:
	case <-time.After(5 * time.Second):
		t.Fatal("the closed computer kept watching its desktops")
	}
}
