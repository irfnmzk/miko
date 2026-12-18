package computer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/problem"
)

var windowsPathAfterFolder = regexp.MustCompile(`[/\\][A-Za-z]:\\`)

var ErrNotOnPC = problem.New("This works only on a container computer, not on a PC.")

type pcHost interface {
	homeFolder(ctx context.Context) (string, error)
	baseFolder(ctx context.Context) (string, error)
	makeFolder(ctx context.Context, folder string) error
	readFile(ctx context.Context, path string) ([]byte, error)
	writeFile(ctx context.Context, path string, content io.Reader) error
	start(ctx context.Context, command pcCommand, output io.Writer) (func() error, error)
}

type pcCommand struct {
	line        string
	directory   string
	environment []string
}

func (computer *Computer) IsPC() bool {
	return computer.options.PC
}

func (computer *Computer) PCRoot() string {
	return computer.options.PCRoot
}

func (computer *Computer) BotHomeOnPC(ctx context.Context, botID string) (string, error) {
	if err := computer.ensurePC(ctx); err != nil {
		return "", err
	}
	return joinOnPC(computer.options.PCRoot, botID+"/home"), nil
}

func (computer *Computer) ensurePC(ctx context.Context) error {
	computer.ensuring.Lock()
	defer computer.ensuring.Unlock()
	if computer.ready {
		return nil
	}
	if err := computer.resolvePCRoot(ctx); err != nil {
		return err
	}
	if err := computer.pcHost.makeFolder(ctx, computer.options.PCRoot); err != nil {
		return fmt.Errorf("make the bots folder on this pc: %w", err)
	}
	computer.ready = true
	return nil
}

func pcHostFor(computer *Computer) pcHost {
	if computer.options.PC && computer.options.SSH != nil {
		return agentPC{runner: computer.runner, system: computer.options.PCSystem, shell: computer.options.PCShell}
	}
	return localPC{}
}

func (computer *Computer) resolvePCRoot(ctx context.Context) error {
	home, err := computer.pcHost.homeFolder(ctx)
	if err != nil {
		return fmt.Errorf("find the home folder on the pc: %w", err)
	}
	computer.userHome = home
	if isFullPath(computer.options.PCRoot) {
		return nil
	}
	base, err := computer.pcHost.baseFolder(ctx)
	if err != nil {
		return fmt.Errorf("find the folder for bots on the pc: %w", err)
	}
	computer.options.PCRoot = joinOnPC(base, computer.options.PCRoot)
	return nil
}

func (computer *Computer) UserHomeOnPC(ctx context.Context) (string, error) {
	if err := computer.ensurePC(ctx); err != nil {
		return "", err
	}
	return computer.userHome, nil
}

func isFullPath(path string) bool {
	return filepath.IsAbs(path) || strings.HasPrefix(path, "/") || (len(path) > 2 && path[1] == ':')
}

func withForwardSlashes(path string) string {
	return strings.ReplaceAll(path, `\`, "/")
}

func windowsPathInside(path string) (string, bool) {
	match := windowsPathAfterFolder.FindStringIndex(path)
	if match == nil {
		return "", false
	}
	return path[match[0]+1:], true
}

func joinOnPC(folder string, relative string) string {
	separator := "/"
	if strings.Contains(folder, `\`) {
		separator = `\`
		relative = strings.ReplaceAll(relative, "/", `\`)
	}
	return strings.TrimRight(folder, `/\`) + separator + strings.TrimLeft(relative, `/\`)
}

func (computer *Computer) pcPath(hostPath string) (string, error) {
	if windowsPath, found := windowsPathInside(hostPath); found {
		return windowsPath, nil
	}
	if relative, inside := relativeTo(computer.options.HostRoot, hostPath); inside {
		return joinOnPC(computer.options.PCRoot, filepath.ToSlash(relative)), nil
	}
	if isFullPath(hostPath) {
		return hostPath, nil
	}
	return "", fmt.Errorf("%s is not a full path on this pc", hostPath)
}

func (computer *Computer) readFileOnPC(ctx context.Context, hostPath string) ([]byte, error) {
	if err := computer.ensurePC(ctx); err != nil {
		return nil, err
	}
	path, err := computer.pcPath(hostPath)
	if err != nil {
		return nil, err
	}
	content, err := computer.pcHost.readFile(ctx, path)
	if errors.Is(err, harness.ErrFileNotFound) {
		return nil, fmt.Errorf("read %s: %w", path, harness.ErrFileNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return content, nil
}

func (computer *Computer) writeFileOnPC(ctx context.Context, hostPath string, content io.Reader) error {
	if err := computer.ensurePC(ctx); err != nil {
		return err
	}
	path, err := computer.pcPath(hostPath)
	if err != nil {
		return err
	}
	if err := computer.pcHost.writeFile(ctx, path, content); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func (computer *Computer) startOnPC(ctx context.Context, request harness.MachineCommand) (harness.MachineProcess, error) {
	if err := computer.ensurePC(ctx); err != nil {
		return nil, err
	}
	directory, err := computer.pcPath(request.Directory)
	if err != nil {
		return nil, err
	}
	run := &process{computer: computer, id: newRunID(), output: newTailBuffer(outputLimit), done: make(chan struct{})}
	runCtx, stop := context.WithTimeout(context.Background(), commandTimeout)
	run.stop = stop
	environment := append(append([]string{}, request.Environment...), request.Secrets...)
	if botID, found := computer.botOfPCPath(directory); found {
		environment = append(environment, "MIKO_BOT_ID="+botID)
	}
	wait, err := computer.pcHost.start(runCtx, pcCommand{line: computer.pcLine(request), directory: directory, environment: environment}, run.output)
	if err != nil {
		stop()
		return nil, fmt.Errorf("run %q on this pc: %w", request.Line, err)
	}
	run.waitRun = wait
	computer.track(run)
	go run.wait()
	return run, nil
}

func (computer *Computer) botOfPCPath(directory string) (string, bool) {
	root := strings.TrimRight(withForwardSlashes(computer.options.PCRoot), "/") + "/"
	relative, inside := strings.CutPrefix(withForwardSlashes(directory), root)
	if !inside {
		return "", false
	}
	botID, _, _ := strings.Cut(relative, "/")
	return botID, botIDPattern.MatchString(botID)
}
