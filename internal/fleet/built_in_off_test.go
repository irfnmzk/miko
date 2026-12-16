package fleet

import (
	"context"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/device"
	"github.com/irfnmzk/miko/internal/store"
)

func newFixtureWithoutBuiltIn(t *testing.T) fixture {
	t.Helper()
	test := newFixture(t, "docker")
	test.service.options.BuiltInOff = true
	return test
}

func TestAServerWithoutTheBuiltInHidesIt(t *testing.T) {
	test := newFixtureWithoutBuiltIn(t)

	computers, err := test.service.List(context.Background())

	if err != nil || len(computers) != 0 {
		t.Fatalf("expected no computers listed, got %+v, %v", computers, err)
	}
}

func TestABotOnAnOffBuiltInIsOffline(t *testing.T) {
	test := newFixtureWithoutBuiltIn(t)
	test.addBot(t, "bot1")

	err := test.service.Reach(context.Background(), "bot1")

	if !computer.IsOffline(err) {
		t.Fatalf("expected the bot's computer to be offline, got %v", err)
	}
}

func TestNewBotsGoToTheFirstOtherComputerWhenTheBuiltInIsOff(t *testing.T) {
	test := newFixtureWithoutBuiltIn(t)
	if got := test.service.DefaultComputer(context.Background()); got != store.BuiltInComputerID {
		t.Fatalf("expected nowhere better than the built-in yet, got %q", got)
	}
	laptop := test.addUnreachableComputer(t)

	if got := test.service.DefaultComputer(context.Background()); got != laptop {
		t.Fatalf("expected new bots on %q, got %q", laptop, got)
	}
}

func TestNewBotsStayOnTheBuiltInWhenItIsOn(t *testing.T) {
	test := newFixture(t, "docker")
	test.addUnreachableComputer(t)

	if got := test.service.DefaultComputer(context.Background()); got != store.BuiltInComputerID {
		t.Fatalf("expected the built-in, got %q", got)
	}
}

func TestStoppingAnOffBuiltInDoesNothing(t *testing.T) {
	test := newFixtureWithoutBuiltIn(t)

	if err := test.service.StopBuiltIn(context.Background()); err != nil {
		t.Fatalf("expected nothing to stop, got %v", err)
	}
}

func TestBotsLeftOnAnOffBuiltInMoveToTheFirstComputerAdded(t *testing.T) {
	test := newFixtureWithoutBuiltIn(t)
	test.addBot(t, "bot1")
	ctx := context.Background()

	created, err := test.service.CreateDevice(ctx, api.CreateDeviceRequest{Name: "Laptop", HostKey: device.PublicKey(newHostKey(t))})
	if err != nil {
		t.Fatalf("create device: %v", err)
	}

	if got, _ := test.store.BotComputer(ctx, "bot1"); got != created.Computer.ID {
		t.Fatalf("expected bot1 on the new computer, got %q", got)
	}
	if len(created.Computer.BotIDs) != 1 {
		t.Fatalf("expected the new computer to list bot1, got %+v", created.Computer.BotIDs)
	}
}

func TestBotsStayOnARunningBuiltInWhenAComputerIsAdded(t *testing.T) {
	test := newFixture(t, "docker")
	test.addBot(t, "bot1")
	ctx := context.Background()

	test.service.CreateDevice(ctx, api.CreateDeviceRequest{Name: "Laptop", HostKey: device.PublicKey(newHostKey(t))})

	if got, _ := test.store.BotComputer(ctx, "bot1"); got != store.BuiltInComputerID {
		t.Fatalf("expected bot1 to stay on the built-in computer, got %q", got)
	}
}
