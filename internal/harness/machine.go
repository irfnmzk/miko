package harness

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

var ErrFileNotFound = errors.New("file not found")

const (
	ForegroundLimit = time.Minute
	BackgroundLimit = 4 * time.Hour
)

type MachineCommand struct {
	Line         string
	Directory    string
	Environment  []string
	Secrets      []string
	WindowsLine  string
	Timeout      time.Duration
	ApprovalWait time.Duration
}

type MachineProcess interface {
	Output() []byte
	Done() <-chan struct{}
	ExitCode() int
	Kill()
}

type Machine interface {
	ReadFile(ctx context.Context, path string) ([]byte, error)
	WriteFile(ctx context.Context, path string, content io.Reader) error
	Start(ctx context.Context, command MachineCommand) (MachineProcess, error)
}

type MachineFinder func(ctx context.Context, agentSessionID string) (Machine, error)

type Backgrounder func(ctx context.Context, agentSessionID string, line string, process MachineProcess) (string, error)

func MovedNote(jobID string, steered bool) string {
	reason := "The command ran longer than a minute"
	if steered {
		reason = "The user sent a message"
	}
	return fmt.Sprintf("[%s, so miko moved it to the background as %s. It keeps running, and you get a message only when it ends. If it finishes on its own, end your turn unless other work does not need its result. If it is a server or watcher, do not end your turn to wait for it: call read_background with ready_port or ready_text, then go on with the work. Read its output with read_background or stop it with kill_background.]", reason, jobID)
}

const (
	ShellBash       = "bash"
	ShellPowerShell = "powershell"
)

type ShellFinder func(ctx context.Context, folder string) string
