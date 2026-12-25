package computer

import (
	"context"
	"fmt"
)

type AgentContainer struct {
	Name      string
	Volume    string
	Image     string
	Server    string
	JoinToken string
}

func (host *Host) StartAgent(ctx context.Context, wanted AgentContainer, progress Progress) error {
	options := host.computer.options
	options.Name, options.Image = wanted.Name, wanted.Image
	target := &Computer{options: options, runner: host.computer.runner}
	state, err := target.containerState(ctx)
	if err != nil {
		return err
	}
	if state.exists && state.spec == wanted.Image {
		return target.startStopped(ctx, state, progress)
	}
	if err := target.ensureImage(ctx, progress); err != nil {
		return err
	}
	if state.exists {
		if _, err := target.docker(ctx, nil, "rm", "--force", wanted.Name); err != nil {
			return fmt.Errorf("replace computer: %w", err)
		}
	}
	progress("Starting…")
	if _, err := target.docker(ctx, nil, wanted.runArguments()...); err != nil {
		return fmt.Errorf("create computer: %w", err)
	}
	return nil
}

func (computer *Computer) startStopped(ctx context.Context, state containerState, progress Progress) error {
	if state.running {
		return nil
	}
	progress("Starting…")
	if _, err := computer.docker(ctx, nil, "start", computer.options.Name); err != nil {
		return fmt.Errorf("start computer: %w", err)
	}
	return nil
}

func (wanted AgentContainer) runArguments() []string {
	return []string{
		"run", "--detach", "--restart", "unless-stopped", "--name", wanted.Name, "--label", specLabel + "=" + wanted.Image,
		"--hostname", Hostname, "--init", "--shm-size", "1g",
		"--env", "MIKO_SERVER=" + wanted.Server, "--env", "MIKO_JOIN_TOKEN=" + wanted.JoinToken,
		"--volume", wanted.Volume + ":" + BoxHome, wanted.Image,
	}
}
