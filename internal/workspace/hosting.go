package workspace

import (
	"os/exec"
	"path/filepath"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
)

var containerCommands = []string{"docker", "podman"}

func hostingRules(desktop bool, localMachine bool) api.Hosting {
	if desktop {
		return api.Hosting{Mode: api.HostingDesktop, LocalMachine: localMachine}
	}
	return api.Hosting{Mode: api.HostingServer, Members: true, Devices: true, StandaloneComputers: true, LocalMachine: localMachine, RegisterPC: true}
}

func localMachineOf(settings Settings, installed func(command string) bool) (string, bool) {
	if !settings.Desktop {
		return settings.ContainerCommand, settings.LocalMachine
	}
	if installed(settings.ContainerCommand) {
		return settings.ContainerCommand, true
	}
	for _, command := range containerCommands {
		if installed(command) {
			return command, true
		}
	}
	return settings.ContainerCommand, false
}

func onPath(command string) bool {
	_, err := exec.LookPath(command)
	return err == nil
}

func pcRoot(home string) string {
	base, err := computer.PCBaseFolder()
	if err != nil {
		return filepath.Join(home, "pc", "bots")
	}
	return filepath.Join(base, "miko", "local", "bots")
}
