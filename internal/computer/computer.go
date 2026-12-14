package computer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/problem"
)

const (
	BoxHome       = "/home/miko"
	BoxBotsRoot   = BoxHome + "/bots"
	Hostname      = "miko-computer"
	dockerTimeout = time.Minute
)

type Options struct {
	Command      string
	Image        string
	Name         string
	Volume       string
	Network      string
	HostRoot     string
	Memory       string
	SharedMemory string
	Processes    int
}

type Computer struct {
	options  Options
	ensuring sync.Mutex
	ready    bool
	runs     sync.Mutex
	running  map[string]*process
	gateway  gatewayAddress
	desktops desktopStates
}

func New(options Options) *Computer {
	if options.Command == "" {
		options.Command = "docker"
	}
	if options.Image == "" {
		options.Image = BuiltInImage()
	}
	if options.Memory == "" {
		options.Memory = "4g"
	}
	if options.SharedMemory == "" {
		options.SharedMemory = "1g"
	}
	if options.Processes == 0 {
		options.Processes = 2048
	}
	return &Computer{options: options, running: map[string]*process{}, desktops: desktopStates{awake: map[string]time.Time{}}}
}

func (computer *Computer) Ensure(ctx context.Context) error {
	computer.ensuring.Lock()
	defer computer.ensuring.Unlock()
	if computer.ready {
		return nil
	}
	state, err := computer.containerState(ctx)
	if err != nil {
		return err
	}
	if err := computer.bringUp(ctx, state); err != nil {
		return err
	}
	computer.forgetGateway()
	computer.ready = true
	return nil
}

func (computer *Computer) Close() {
	computer.runs.Lock()
	running := make([]*process, 0, len(computer.running))
	for _, run := range computer.running {
		running = append(running, run)
	}
	computer.runs.Unlock()
	for _, run := range running {
		run.Kill()
	}
}

func (computer *Computer) docker(ctx context.Context, input []byte, arguments ...string) ([]byte, error) {
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, dockerTimeout)
		defer cancel()
	}
	command := exec.CommandContext(ctx, computer.options.Command, arguments...)
	if input != nil {
		command.Stdin = bytes.NewReader(input)
	}
	var output, errorOutput bytes.Buffer
	command.Stdout = &output
	command.Stderr = &errorOutput
	if err := command.Run(); err != nil {
		return output.Bytes(), dockerProblem(err, errorOutput.String())
	}
	return output.Bytes(), nil
}

func dockerProblem(err error, errorOutput string) error {
	if errors.Is(err, exec.ErrNotFound) {
		return problem.New("Bots need Docker to run their computer. Install Docker Desktop (Windows, macOS) or Docker Engine (Linux), then send the message again.")
	}
	message := strings.TrimSpace(errorOutput)
	if isDaemonDown(message) {
		return problem.New("Docker is installed but not running. Start Docker, then send the message again.")
	}
	if message == "" {
		return err
	}
	return fmt.Errorf("%w: %s", err, message)
}

func isDaemonDown(message string) bool {
	lower := strings.ToLower(message)
	return strings.Contains(lower, "cannot connect to the docker daemon") ||
		strings.Contains(lower, "is the docker daemon running") ||
		strings.Contains(lower, "unable to connect to podman") ||
		strings.Contains(lower, "dockerdesktoplinuxengine") ||
		strings.Contains(lower, "error during connect")
}

func (computer *Computer) forgetIfStopped(err error) {
	if err == nil || !strings.Contains(err.Error(), "is not running") {
		return
	}
	computer.ensuring.Lock()
	defer computer.ensuring.Unlock()
	computer.ready = false
}
