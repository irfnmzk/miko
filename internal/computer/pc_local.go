package computer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/irfnmzk/miko/internal/console"
	"github.com/irfnmzk/miko/internal/harness"
)

const leftoverOutputWait = 2 * time.Second

type localPC struct{}

func (localPC) makeFolder(ctx context.Context, folder string) error {
	return os.MkdirAll(folder, 0o755)
}

func (localPC) readFile(ctx context.Context, path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, harness.ErrFileNotFound
	}
	return content, err
}

func (localPC) writeFile(ctx context.Context, path string, content io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if _, err := io.Copy(file, content); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

func (localPC) start(ctx context.Context, request pcCommand, output io.Writer) (func() error, error) {
	if err := os.MkdirAll(request.directory, 0o755); err != nil {
		return nil, fmt.Errorf("make the folder %s: %w", request.directory, err)
	}
	program, arguments := shellFor(request.line)
	command := exec.CommandContext(ctx, program, arguments...)
	command.Dir = request.directory
	command.Env = append(os.Environ(), request.environment...)
	command.Stdout = output
	command.Stderr = output
	command.WaitDelay = leftoverOutputWait
	console.HideWindow(command)
	startOwnProcessGroup(command)
	command.Cancel = func() error {
		killProcessTree(command)
		return nil
	}
	if err := command.Start(); err != nil {
		return nil, err
	}
	wait := func() error {
		err := command.Wait()
		if errors.Is(err, exec.ErrWaitDelay) {
			return nil
		}
		return err
	}
	return wait, nil
}

func (localPC) exists(ctx context.Context, path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (localPC) homeFolder(ctx context.Context) (string, error) {
	return os.UserHomeDir()
}

func (localPC) baseFolder(ctx context.Context) (string, error) {
	return PCBaseFolder()
}
