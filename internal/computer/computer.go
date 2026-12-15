package computer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	BoxHome       = "/home/miko"
	BoxBotsRoot   = BoxHome + "/bots"
	Hostname      = "miko-computer"
	dockerTimeout = time.Minute

	commandNotFoundExitCode = 127
)

type Options struct {
	SSH          *SSHTarget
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
	runner   runner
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
	return &Computer{options: options, runner: runnerFor(options), running: map[string]*process{}, desktops: desktopStates{awake: map[string]time.Time{}}}
}

func runnerFor(options Options) runner {
	if options.SSH != nil {
		return newSSHRunner(*options.SSH, options.Command)
	}
	return localRunner{command: options.Command}
}

func (computer *Computer) IsRemote() bool {
	return computer.options.SSH != nil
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
	computer.runner.close()
}

func (computer *Computer) docker(ctx context.Context, input io.Reader, arguments ...string) ([]byte, error) {
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, dockerTimeout)
		defer cancel()
	}
	var output bytes.Buffer
	errorOutput, err := computer.runner.run(ctx, input, &output, arguments)
	if err != nil {
		return output.Bytes(), computer.dockerProblem(err, errorOutput)
	}
	return output.Bytes(), nil
}

func (computer *Computer) stream(ctx context.Context, input io.Reader, output io.Writer, arguments ...string) error {
	errorOutput, err := computer.runner.run(ctx, input, output, arguments)
	if err != nil {
		return computer.dockerProblem(err, errorOutput)
	}
	return nil
}

func (computer *Computer) dockerProblem(err error, errorOutput string) error {
	if IsOffline(err) {
		return err
	}
	if errors.Is(err, exec.ErrNotFound) || (!computer.IsRemote() && errors.Is(err, fs.ErrNotExist)) {
		return offlineProblem(fmt.Sprintf("%s isn't installed on this machine.", computer.runtimeName()))
	}
	message := strings.TrimSpace(errorOutput)
	if computer.IsRemote() && exitCodeOf(err) == commandNotFoundExitCode {
		return offlineProblem(fmt.Sprintf("%s is not installed on %s. Install it there, then try again.", computer.runtimeName(), computer.remotePlace()))
	}
	if isDaemonDown(message) {
		return offlineProblem(fmt.Sprintf("%s is installed but not running.", computer.runtimeName()))
	}
	if message == "" {
		return err
	}
	return fmt.Errorf("%w: %s", err, message)
}

func (computer *Computer) remotePlace() string {
	if computer.options.SSH.Host == "" {
		return "that device"
	}
	return computer.options.SSH.Host
}

func (computer *Computer) runtimeName() string {
	if strings.HasPrefix(filepath.Base(computer.options.Command), "podman") {
		return "Podman"
	}
	return "Docker"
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
