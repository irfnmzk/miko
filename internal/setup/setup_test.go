package setup

import (
	"context"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
)

func TestTheStatusJoinsTheAgentAndTheBuiltInComputer(t *testing.T) {
	service := New(Options{
		Agent: func(context.Context) harness.Readiness {
			return harness.Readiness{Name: "Kiro", Installed: true, InstallCommand: "install", SignInCommand: "kiro-cli login"}
		},
		BuiltIn: func(context.Context) api.MachineCheck {
			return api.MachineCheck{Online: false, Message: "Podman is installed but not running."}
		},
		BuiltInOn:     true,
		OtherMachines: func(context.Context) int { return 1 },
		Runtime:       "podman",
		System:        "linux",
	})

	status := service.Status(context.Background())

	if status.System != "linux" || !status.Agent.Installed || status.Agent.SignedIn || status.Agent.SignInCommand != "kiro-cli login" {
		t.Fatalf("unexpected agent status %+v", status)
	}
	if status.Computer.Ready || status.Computer.Message != "Podman is installed but not running." || status.Computer.Runtime != "podman" || status.Computer.OtherComputers != 1 {
		t.Fatalf("unexpected computer status %+v", status.Computer)
	}
}

func TestWithoutTheBuiltInTheComputerIsReadyOnceAnotherIsAdded(t *testing.T) {
	added := 0
	service := New(Options{
		Agent: func(context.Context) harness.Readiness { return harness.Readiness{Name: "Kiro"} },
		BuiltIn: func(context.Context) api.MachineCheck {
			t.Fatal("the built-in computer is off and should not be checked")
			return api.MachineCheck{}
		},
		OtherMachines: func(context.Context) int { return added },
	})

	if status := service.Status(context.Background()); status.Computer.Ready || status.Computer.BuiltIn {
		t.Fatalf("expected no computer yet, got %+v", status.Computer)
	}
	added = 1
	if status := service.Status(context.Background()); !status.Computer.Ready {
		t.Fatalf("expected the added computer to count, got %+v", status.Computer)
	}
}

func TestTheDesktopIsReadyWithThisPCAlone(t *testing.T) {
	service := New(Options{
		Agent:         func(context.Context) harness.Readiness { return harness.Readiness{} },
		ThisPC:        true,
		OtherMachines: func(context.Context) int { return 0 },
	})
	if !service.Status(context.Background()).Computer.Ready {
		t.Fatal("the desktop wasn't ready with this pc")
	}
}
