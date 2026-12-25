package computer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

type AgentContainer struct {
	Name         string
	Volume       string
	Image        string
	Server       string
	JoinToken    string
	Fresh        bool
	Privileged   bool
	DockerVolume string
}

func (host *Host) StartAgent(ctx context.Context, wanted AgentContainer, progress Progress) (bool, error) {
	options := host.computer.options
	options.Name, options.Image = wanted.Name, wanted.Image
	target := &Computer{options: options, runner: host.computer.runner}
	state, err := target.containerState(ctx)
	if err != nil {
		return false, err
	}
	if state.exists && state.spec == wanted.spec() && !wanted.Fresh {
		return false, target.startStopped(ctx, state, progress)
	}
	if err := target.ensureImage(ctx, progress); err != nil {
		return false, err
	}
	if state.exists {
		if _, err := target.docker(ctx, nil, "rm", "--force", wanted.Name); err != nil {
			return false, fmt.Errorf("replace computer: %w", err)
		}
	}
	progress("Starting the computer…")
	if _, err := target.docker(ctx, nil, wanted.runArguments()...); err != nil {
		return false, fmt.Errorf("create computer: %w", err)
	}
	return true, nil
}

func (wanted AgentContainer) spec() string {
	digest := sha256.Sum256([]byte(strings.Join([]string{wanted.Image, wanted.Server, wanted.Volume, wanted.DockerVolume, strconv.FormatBool(wanted.Privileged)}, "\n")))
	return hex.EncodeToString(digest[:6])
}

func (computer *Computer) startStopped(ctx context.Context, state containerState, progress Progress) error {
	if state.running {
		return nil
	}
	progress("Starting the computer…")
	if _, err := computer.docker(ctx, nil, "start", computer.options.Name); err != nil {
		return fmt.Errorf("start computer: %w", err)
	}
	return nil
}

func (wanted AgentContainer) runArguments() []string {
	arguments := []string{
		"run", "--detach", "--name", wanted.Name, "--label", specLabel + "=" + wanted.spec(),
		"--hostname", Hostname, "--init", "--shm-size", "1g",
		"--env", "MIKO_SERVER=" + wanted.Server, "--env", "MIKO_JOIN_TOKEN=" + wanted.JoinToken,
		"--volume", wanted.Volume + ":" + BoxHome,
	}
	if wanted.Privileged {
		arguments = append(arguments, "--privileged")
	}
	if wanted.DockerVolume != "" {
		arguments = append(arguments, "--volume", wanted.DockerVolume+":/var/lib/docker")
	}
	return append(arguments, wanted.Image)
}
