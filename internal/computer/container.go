package computer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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
	if computer.options.Standalone {
		return containerState{exists: true, running: computer.isConnected()}, nil
	}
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

func (computer *Computer) isConnected() bool {
	return computer.options.Connected == nil || computer.options.Connected()
}

func (computer *Computer) Reachable(ctx context.Context) error {
	if computer.options.PC || computer.options.Wake != nil {
		return nil
	}
	if computer.options.Standalone {
		return computer.Check(ctx)
	}
	_, err := computer.containerState(ctx)
	return err
}

func (computer *Computer) bringUp(ctx context.Context, state containerState, progress Progress) error {
	if state.exists && state.spec != computer.spec() {
		if err := computer.ensureImage(ctx, progress); err != nil {
			return err
		}
		if _, err := computer.docker(ctx, nil, "rm", "--force", computer.options.Name); err != nil {
			return fmt.Errorf("replace computer: %w", err)
		}
		state = containerState{}
	}
	if !state.exists {
		return computer.create(ctx, progress)
	}
	if !state.running {
		progress("Starting…")
		if _, err := computer.docker(ctx, nil, "start", computer.options.Name); err != nil {
			return fmt.Errorf("start computer: %w", err)
		}
	}
	return computer.applyLimits(ctx)
}

func (computer *Computer) create(ctx context.Context, progress Progress) error {
	if err := computer.ensureImage(ctx, progress); err != nil {
		return err
	}
	if err := computer.ensureNetwork(ctx); err != nil {
		return err
	}
	progress("Starting…")
	arguments := append([]string{"run", "--detach", "--name", computer.options.Name, "--label", specLabel + "=" + computer.spec()}, computer.settings()...)
	arguments = append(arguments, computer.limitArguments()...)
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
		"--shm-size", computer.options.SharedMemory,
		"--pids-limit", strconv.Itoa(computer.options.Processes),
		"--publish", "127.0.0.1::" + gatewayPort,
	}
}

func (computer *Computer) limitArguments() []string {
	arguments := []string{}
	if computer.options.CPUs > 0 {
		arguments = append(arguments, "--cpus", strconv.FormatFloat(computer.options.CPUs, 'f', -1, 64))
	}
	if computer.options.MemoryMB > 0 {
		memory := strconv.Itoa(computer.options.MemoryMB) + "m"
		arguments = append(arguments, "--memory", memory, "--memory-swap", memory)
	}
	return arguments
}

func (computer *Computer) applyLimits(ctx context.Context) error {
	limits := computer.limitArguments()
	if len(limits) == 0 {
		return nil
	}
	arguments := append(append([]string{"update"}, limits...), computer.options.Name)
	if _, err := computer.docker(ctx, nil, arguments...); err != nil {
		return fmt.Errorf("set the computer's limits: %w", err)
	}
	return nil
}

func (computer *Computer) Resize(ctx context.Context, cpus float64, memoryMB int) error {
	if computer.options.PC {
		return ErrNotOnPC
	}
	if computer.options.Standalone {
		return fmt.Errorf("a standalone computer's limits are set where it runs")
	}
	computer.ensuring.Lock()
	defer computer.ensuring.Unlock()
	computer.options.CPUs = cpus
	computer.options.MemoryMB = memoryMB
	state, err := computer.containerState(ctx)
	if err != nil {
		return err
	}
	if !state.exists {
		return nil
	}
	return computer.applyLimits(ctx)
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
	if computer.options.PC {
		return nil
	}
	computer.Close()
	computer.ensuring.Lock()
	defer computer.ensuring.Unlock()
	return computer.stopContainer(ctx)
}

func (computer *Computer) stopContainer(ctx context.Context) error {
	computer.ready = false
	computer.forgetGateway()
	if computer.options.Standalone || !computer.runner.installed() {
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

func (computer *Computer) Remove(ctx context.Context) error {
	if computer.options.PC {
		return nil
	}
	computer.Close()
	computer.ensuring.Lock()
	defer computer.ensuring.Unlock()
	computer.ready = false
	computer.forgetGateway()
	if computer.options.Standalone {
		return nil
	}
	state, err := computer.containerState(ctx)
	if err != nil {
		return err
	}
	if !state.exists {
		return nil
	}
	if _, err := computer.docker(ctx, nil, "rm", "--force", computer.options.Name); err != nil {
		return fmt.Errorf("remove computer: %w", err)
	}
	return nil
}
