package workspace

import (
	"context"
	"net"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/fleet"
	"github.com/irfnmzk/miko/internal/harness/kiro"
	"github.com/irfnmzk/miko/internal/harness/kiro/cloud"
)

const CloudComputersVariable = "MIKO_EXPERIMENTAL_KIRO_CLOUD"

func (settings Settings) cloudOn() bool {
	return settings.CloudComputers && !settings.Desktop
}

func kiroCloudOf(settings Settings, computers *fleet.Service, toolsURL string) *kiro.Cloud {
	if !settings.cloudOn() {
		return nil
	}
	image := settings.ComputerImage
	if image == "" {
		image = computer.Image()
	}
	return &kiro.Cloud{
		ComputerOf: computers.CloudComputerOf,
		AccountOf:  computers.CloudAccountOf,
		Image:      image,
		ToolsURL:   toolsURL,
		Docker: func(ctx context.Context, computerID string) (cloud.Docker, error) {
			host, release, err := computers.OpenSandbox(ctx, computerID)
			if err != nil {
				return cloud.Docker{}, err
			}
			go computers.WarmUp(computerID)
			return cloud.Docker{Run: host.Run, Open: host.Open, Close: release}, nil
		},
	}
}

func cloudOf(settings Settings, sandboxes func() *kiro.CloudSandboxes) *fleet.Cloud {
	if !settings.cloudOn() {
		return nil
	}
	return &fleet.Cloud{
		IsGone: kiro.IsSandboxGone,
		Setup: func(ctx context.Context, opened *computer.Computer) error {
			return opened.RunAsRoot(ctx, fleet.DockerSetupScript)
		},
		Docker: cloud.DockerCommand(),
		Create: func(ctx context.Context, ownerID string) (string, string, error) {
			return sandboxes().Create(ctx, ownerID)
		},
		Dial: func(ctx context.Context, sandboxID string, accountID string) (net.Conn, error) {
			return sandboxes().Dial(ctx, sandboxID, accountID)
		},
		Delete: func(ctx context.Context, sandboxID string, accountID string) error {
			return sandboxes().Delete(ctx, sandboxID, accountID)
		},
	}
}
