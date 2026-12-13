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
	imageLabel    = "miko.image"
	pullTimeout   = 15 * time.Minute
	dockerTimeout = time.Minute
)

type Options struct {
	Command  string
	Image    string
	Name     string
	Volume   string
	HostRoot string
}

type Computer struct {
	options  Options
	ensuring sync.Mutex
	ready    bool
	runs     sync.Mutex
	running  map[string]*process
}

func New(options Options) *Computer {
	if options.Command == "" {
		options.Command = "docker"
	}
	return &Computer{options: options, running: map[string]*process{}}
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

type containerState struct {
	exists  bool
	running bool
	image   string
}

func (computer *Computer) containerState(ctx context.Context) (containerState, error) {
	format := fmt.Sprintf(`{{.State.Running}} {{index .Config.Labels %q}}`, imageLabel)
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
		state.image = fields[1]
	}
	return state, nil
}

func (computer *Computer) bringUp(ctx context.Context, state containerState) error {
	if state.exists && state.image != computer.options.Image {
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
	if err := computer.pullImage(ctx); err != nil {
		return err
	}
	_, err := computer.docker(ctx, nil, "run", "--detach",
		"--name", computer.options.Name,
		"--hostname", Hostname,
		"--init",
		"--label", imageLabel+"="+computer.options.Image,
		"--volume", computer.options.Volume+":"+BoxHome,
		computer.options.Image, "sleep", "infinity")
	if err != nil {
		return fmt.Errorf("create computer: %w", err)
	}
	return nil
}

func (computer *Computer) pullImage(ctx context.Context) error {
	if _, err := computer.docker(ctx, nil, "image", "inspect", computer.options.Image); err == nil {
		return nil
	}
	pullCtx, cancel := context.WithTimeout(ctx, pullTimeout)
	defer cancel()
	if _, err := computer.docker(pullCtx, nil, "pull", computer.options.Image); err != nil {
		return fmt.Errorf("download computer image %s: %w", computer.options.Image, err)
	}
	return nil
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
		strings.Contains(lower, "unable to connect to podman")
}

func (computer *Computer) forgetIfStopped(err error) {
	if err == nil || !strings.Contains(err.Error(), "is not running") {
		return
	}
	computer.ensuring.Lock()
	defer computer.ensuring.Unlock()
	computer.ready = false
}
