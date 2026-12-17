package computer

import (
	"bytes"
	"context"
	"io"
	"net"
	"os/exec"

	"github.com/irfnmzk/miko/internal/console"
)

type localRunner struct {
	command string
}

func (local localRunner) run(ctx context.Context, input io.Reader, output io.Writer, arguments []string) (string, error) {
	command := exec.CommandContext(ctx, local.command, arguments...)
	console.HideWindow(command)
	if input != nil {
		command.Stdin = input
	}
	var errorOutput bytes.Buffer
	command.Stdout = output
	command.Stderr = &errorOutput
	err := command.Run()
	return errorOutput.String(), err
}

func (local localRunner) start(ctx context.Context, input io.Reader, arguments []string, output io.Writer, onCancel func()) (func() error, error) {
	command := exec.CommandContext(ctx, local.command, arguments...)
	console.HideWindow(command)
	command.Stdin = input
	command.Stdout = output
	command.Stderr = output
	command.Cancel = func() error {
		onCancel()
		return command.Process.Kill()
	}
	if err := command.Start(); err != nil {
		return nil, err
	}
	return command.Wait, nil
}

func (local localRunner) dial(ctx context.Context, address string) (net.Conn, error) {
	var dialer net.Dialer
	return dialer.DialContext(ctx, "tcp", address)
}

func (local localRunner) installed() bool {
	_, err := exec.LookPath(local.command)
	return err == nil
}

func (local localRunner) close() {}
