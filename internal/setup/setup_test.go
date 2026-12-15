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
		BuiltIn: func(context.Context) api.ComputerCheck {
			return api.ComputerCheck{Online: false, Message: "Podman is installed but not running."}
		},
		OtherComputers: func(context.Context) int { return 1 },
		Runtime:        "podman",
		System:         "linux",
	})

	status := service.Status(context.Background())

	if status.System != "linux" || !status.Agent.Installed || status.Agent.SignedIn || status.Agent.SignInCommand != "kiro-cli login" {
		t.Fatalf("unexpected agent status %+v", status)
	}
	if status.Computer.Ready || status.Computer.Message != "Podman is installed but not running." || status.Computer.Runtime != "podman" || status.Computer.OtherComputers != 1 {
		t.Fatalf("unexpected computer status %+v", status.Computer)
	}
}
