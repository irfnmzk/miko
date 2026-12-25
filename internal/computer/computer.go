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
	SSH              *SSHTarget
	Standalone       bool
	PC               bool
	PCRoot           string
	PCBase           string
	PCSystem         string
	PCShell          string
	Command          string
	CommandArguments []string
	Wake             func(ctx context.Context, progress Progress) error
	Connected        func() bool
	Sleep            func(ctx context.Context) error
	Image            string
	LocalImage       bool
	Name             string
	Volume           string
	Network          string
	HostRoot         string
	CPUs             float64
	MemoryMB         int
	SharedMemory     string
	Processes        int
	IdleAfter        time.Duration
	BeforeStop       func(ctx context.Context) bool
	Now              func() time.Time
}

type Progress func(step string)

type Computer struct {
	options    Options
	runner     runner
	ensuring   sync.Mutex
	ready      bool
	runs       sync.Mutex
	running    map[string]*process
	gateway    gatewayAddress
	desktops   desktopStates
	use        usage
	pcHost     pcHost
	userHome   string
	pcBots     pcBotFolders
	mikoFolder string
	closed     chan struct{}
	closeOnce  sync.Once
}

func New(options Options) *Computer {
	if options.Command == "" && !options.Standalone && !options.PC {
		options.Command = "docker"
	}
	if options.Image == "" {
		options.Image = Image()
	}
	if options.SharedMemory == "" {
		options.SharedMemory = "1g"
	}
	if options.Processes == 0 {
		options.Processes = 2048
	}
	if options.IdleAfter == 0 {
		options.IdleAfter = DefaultIdleAfter
	}
	if options.Now == nil {
		options.Now = time.Now
	}
	computer := &Computer{options: options, runner: runnerFor(options), running: map[string]*process{}, closed: make(chan struct{}), desktops: desktopStates{awake: map[string]time.Time{}}}
	computer.pcHost = pcHostFor(computer)
	computer.use.lastUsed = options.Now()
	return computer
}

func runnerFor(options Options) runner {
	if options.SSH != nil {
		return newSSHRunner(*options.SSH, options.Command, options.CommandArguments...)
	}
	return localRunner{command: options.Command}
}

func (computer *Computer) IsRemote() bool {
	return computer.options.SSH != nil
}

func (computer *Computer) IsStandalone() bool {
	return computer.options.Standalone && computer.options.Wake == nil
}

func (computer *Computer) Ensure(ctx context.Context) error {
	return computer.EnsureWithProgress(ctx, func(string) {})
}

func (computer *Computer) EnsureWithProgress(ctx context.Context, progress Progress) error {
	if computer.options.PC {
		return computer.ensurePC(ctx)
	}
	computer.ensuring.Lock()
	defer computer.ensuring.Unlock()
	if computer.options.Wake != nil {
		if err := computer.options.Wake(ctx, progress); err != nil {
			return err
		}
	}
	if computer.ready {
		return nil
	}
	if computer.options.Standalone {
		if _, err := computer.inside(ctx, nil, execution{}, "true"); err != nil {
			return err
		}
		computer.ready = true
		return nil
	}
	state, err := computer.containerState(ctx)
	if err != nil {
		return err
	}
	if err := computer.bringUp(ctx, state, progress); err != nil {
		return err
	}
	computer.forgetGateway()
	computer.markUsed()
	computer.ready = true
	return nil
}

func (computer *Computer) RunAsRoot(ctx context.Context, script string) error {
	if _, err := computer.inside(ctx, nil, execution{root: true}, "bash", "-c", script); err != nil {
		return fmt.Errorf("run as root on the computer: %w", err)
	}
	return nil
}

func (computer *Computer) Close() {
	computer.closeOnce.Do(func() { close(computer.closed) })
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

type execution struct {
	input       io.Reader
	root        bool
	environment []string
}

func (computer *Computer) insideArguments(run execution, command []string) []string {
	if computer.options.Standalone {
		arguments := []string{}
		if run.root {
			arguments = append(arguments, "sudo", "--non-interactive")
		}
		if len(run.environment) > 0 {
			arguments = append(append(arguments, "env"), run.environment...)
		}
		return append(arguments, command...)
	}
	arguments := []string{"exec"}
	if run.input != nil {
		arguments = append(arguments, "--interactive")
	}
	if run.root {
		arguments = append(arguments, "--user", "root")
	}
	for _, variable := range run.environment {
		arguments = append(arguments, "--env", variable)
	}
	arguments = append(arguments, computer.options.Name)
	return append(arguments, command...)
}

func (computer *Computer) inside(ctx context.Context, output io.Writer, run execution, command ...string) ([]byte, error) {
	arguments := computer.insideArguments(run, command)
	if output != nil {
		return nil, computer.stream(ctx, run.input, output, arguments...)
	}
	return computer.docker(ctx, run.input, arguments...)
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
	message := strings.TrimSpace(errorOutput)
	if computer.options.Standalone {
		return withMessage(err, message)
	}
	if errors.Is(err, exec.ErrNotFound) || (!computer.IsRemote() && errors.Is(err, fs.ErrNotExist)) {
		return offlineProblem(fmt.Sprintf("%s isn't installed on this machine.", computer.runtimeName()))
	}
	if computer.IsRemote() && exitCodeOf(err) == commandNotFoundExitCode {
		return offlineProblem(fmt.Sprintf("%s is not installed on %s. Install it there, then try again.", computer.runtimeName(), computer.options.SSH.Host))
	}
	if isDaemonDown(message) {
		return offlineProblem(fmt.Sprintf("%s is installed but not running.", computer.runtimeName()))
	}
	return withMessage(err, message)
}

func withMessage(err error, message string) error {
	if message == "" {
		return err
	}
	return fmt.Errorf("%w: %s", err, message)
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
	if err == nil || !isStoppedOrGone(err.Error()) {
		return
	}
	computer.ensuring.Lock()
	defer computer.ensuring.Unlock()
	computer.ready = false
}

func isStoppedOrGone(message string) bool {
	lower := strings.ToLower(message)
	return strings.Contains(lower, "is not running") || strings.Contains(lower, "no such container")
}
