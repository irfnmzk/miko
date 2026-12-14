package computer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

const (
	specLabel   = "miko.spec"
	gatewayPort = "6080"
)

type containerState struct {
	exists  bool
	running bool
	spec    string
}

func (computer *Computer) containerState(ctx context.Context) (containerState, error) {
	format := fmt.Sprintf(`{{.State.Running}} {{index .Config.Labels %q}}`, specLabel)
	output, err := computer.docker(ctx, nil, "container", "inspect", "--format", format, computer.options.Name)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "no such") {
			return containerState{}, nil
		}
		return containerState{}, err
	}
	fields := strings.Fields(string(output))
	state := containerState{exists: true, running: len(fields) > 0 && fields[0] == "true"}
	if len(fields) > 1 {
		state.spec = fields[1]
	}
	return state, nil
}

func (computer *Computer) bringUp(ctx context.Context, state containerState) error {
	if state.exists && state.spec != computer.spec() {
		if _, err := computer.docker(ctx, nil, "rm", "--force", computer.options.Name); err != nil {
			return fmt.Errorf("replace computer: %w", err)
		}
		state = containerState{}
	}
	if !state.exists {
		return computer.create(ctx)
	}
	if !state.running {
		if _, err := computer.docker(ctx, nil, "start", computer.options.Name); err != nil {
			return fmt.Errorf("start computer: %w", err)
		}
	}
	return nil
}

func (computer *Computer) create(ctx context.Context) error {
	if err := computer.ensureImage(ctx); err != nil {
		return err
	}
	if err := computer.ensureNetwork(ctx); err != nil {
		return err
	}
	arguments := append([]string{"run", "--detach", "--name", computer.options.Name, "--label", specLabel + "=" + computer.spec()}, computer.settings()...)
	arguments = append(arguments, computer.options.Image)
	if _, err := computer.docker(ctx, nil, arguments...); err != nil {
		return fmt.Errorf("create computer: %w", err)
	}
	return nil
}

func (computer *Computer) settings() []string {
	return []string{
		"--hostname", Hostname,
		"--init",
		"--network", computer.options.Network,
		"--volume", computer.options.Volume + ":" + BoxHome,
		"--memory", computer.options.Memory,
		"--shm-size", computer.options.SharedMemory,
		"--pids-limit", strconv.Itoa(computer.options.Processes),
		"--publish", "127.0.0.1::" + gatewayPort,
	}
}

func (computer *Computer) spec() string {
	described := append([]string{computer.options.Image}, computer.settings()...)
	digest := sha256.Sum256([]byte(strings.Join(described, "\n")))
	return hex.EncodeToString(digest[:6])
}

func (computer *Computer) ensureNetwork(ctx context.Context) error {
	if _, err := computer.docker(ctx, nil, "network", "inspect", computer.options.Network); err == nil {
		return nil
	}
	if _, err := computer.docker(ctx, nil, "network", "create", computer.options.Network); err != nil {
		return fmt.Errorf("create computer network: %w", err)
	}
	return nil
}

func (computer *Computer) Stop(ctx context.Context) error {
	computer.Close()
	computer.ensuring.Lock()
	defer computer.ensuring.Unlock()
	computer.ready = false
	computer.forgetGateway()
	if _, err := exec.LookPath(computer.options.Command); err != nil {
		return nil
	}
	state, err := computer.containerState(ctx)
	if err != nil {
		return fmt.Errorf("check computer before stopping: %w", err)
	}
	if !state.running {
		return nil
	}
	if _, err := computer.docker(ctx, nil, "stop", "--time", "5", computer.options.Name); err != nil {
		return fmt.Errorf("stop computer: %w", err)
	}
	return nil
}
