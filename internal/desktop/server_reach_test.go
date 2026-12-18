package desktop

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
)

const downServer = "https://miko.example.ts.net"

func savedServerThatIsDown(t *testing.T) (*shell, *recorder, *atomic.Bool) {
	t.Helper()
	opened, seen := newTestShell(t)
	opened.begin()
	if err := opened.connect(downServer + "/pair#code=abcdefghijklmnopqrstuv"); err != nil {
		t.Fatalf("connect: %v", err)
	}
	var up atomic.Bool
	opened.answers = func(string) bool { return up.Load() }
	return opened, seen, &up
}

func authStatusAt(t *testing.T, address string) api.AuthStatus {
	t.Helper()
	response, err := http.Get(strings.TrimRight(address, "/") + "/api/auth/status")
	if err != nil {
		t.Fatalf("read the start page status: %v", err)
	}
	defer response.Body.Close()
	var status api.AuthStatus
	json.NewDecoder(response.Body).Decode(&status)
	return status
}

func TestOpeningTheAppWhileItsServerIsDownShowsWhichServerItCannotReach(t *testing.T) {
	opened, _, _ := savedServerThatIsDown(t)

	address, err := opened.begin()

	if err != nil || !strings.HasPrefix(address, "http://127.0.0.1:") {
		t.Fatalf("address %q, err %v", address, err)
	}
	if status := authStatusAt(t, address); !status.DesktopSetup || status.Unreachable != downServer {
		t.Fatalf("status = %+v", status)
	}
}

func TestRetryingWaitsUntilTheServerAnswersThenOpensIt(t *testing.T) {
	opened, seen, up := savedServerThatIsDown(t)
	opened.begin()

	stillDown := opened.retryServer()
	up.Store(true)
	backUp := opened.retryServer()

	if !errors.Is(stillDown, errStillUnreachable) || backUp != nil {
		t.Fatalf("still down %v, back up %v", stillDown, backUp)
	}
	if last := seen.addresses[len(seen.addresses)-1]; last != downServer+"/" {
		t.Fatalf("opened %q", last)
	}
}

func TestSwitchingToAServerThatIsDownShowsTheStartPageInstead(t *testing.T) {
	opened, seen, _ := savedServerThatIsDown(t)
	opened.switchTo(localTarget)

	opened.switchTo(downServer)

	last := seen.addresses[len(seen.addresses)-1]
	if !strings.HasPrefix(last, "http://127.0.0.1:") || opened.unreachableServer() != downServer {
		t.Fatalf("opened %q, unreachable %q", last, opened.unreachableServer())
	}
}

func TestAServerThatStopsAnsweringIsShownAsDownAfterThreeChecks(t *testing.T) {
	opened, seen, _ := savedServerThatIsDown(t)
	before := len(seen.addresses)

	go opened.watchServer(5 * time.Millisecond)

	deadline := time.Now().Add(2 * time.Second)
	for opened.unreachableServer() == "" && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if opened.unreachableServer() != downServer || len(seen.addressesSince(before)) == 0 {
		t.Fatalf("unreachable %q after %q", opened.unreachableServer(), seen.addressesSince(before))
	}
}
