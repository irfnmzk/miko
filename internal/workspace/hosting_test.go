package workspace

import (
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

func installedOnly(commands ...string) func(string) bool {
	return func(command string) bool {
		for _, found := range commands {
			if found == command {
				return true
			}
		}
		return false
	}
}

func TestTheDesktopSharesWithPhonesButHasNoMembersOrStandaloneComputers(t *testing.T) {
	rules := hostingRules(true, true)
	want := api.Hosting{Mode: api.HostingDesktop, Devices: true, LocalMachine: true, PhoneSharing: true}
	if rules != want {
		t.Fatalf("rules = %+v, want %+v", rules, want)
	}
}

func TestAServerAllowsMembersDevicesAndStandaloneComputers(t *testing.T) {
	rules := hostingRules(false, false)
	want := api.Hosting{Mode: api.HostingServer, Members: true, Devices: true, StandaloneComputers: true, RegisterPC: true}
	if rules != want {
		t.Fatalf("rules = %+v, want %+v", rules, want)
	}
}

func TestAServerUsesTheLocalMachineOnlyWhenAsked(t *testing.T) {
	_, on := localMachineOf(Settings{ContainerCommand: "docker"}, installedOnly("docker"))
	if on {
		t.Fatal("a server used the local machine without --local-machine")
	}
	_, on = localMachineOf(Settings{ContainerCommand: "docker", LocalMachine: true}, installedOnly())
	if !on {
		t.Fatal("a server ignored --local-machine")
	}
}

func TestTheDesktopUsesTheLocalMachineWhenDockerOrPodmanIsInstalled(t *testing.T) {
	command, on := localMachineOf(Settings{Desktop: true, ContainerCommand: "docker"}, installedOnly("podman"))
	if !on || command != "podman" {
		t.Fatalf("command = %q, on = %v; want podman, true", command, on)
	}
	_, on = localMachineOf(Settings{Desktop: true, ContainerCommand: "docker"}, installedOnly())
	if on {
		t.Fatal("the desktop offered the local machine without docker or podman")
	}
}
