package harness

import (
	"context"
	"errors"
	"io"
)

var ErrFileNotFound = errors.New("file not found")

type MachineCommand struct {
	Line        string
	Directory   string
	Environment []string
}

type MachineProcess interface {
	Output() []byte
	Done() <-chan struct{}
	ExitCode() int
	Kill()
}

type Machine interface {
	Ensure(ctx context.Context) error
	ReadFile(ctx context.Context, path string) ([]byte, error)
	WriteFile(ctx context.Context, path string, content io.Reader) error
	Start(ctx context.Context, command MachineCommand) (MachineProcess, error)
}
