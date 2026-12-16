package computer

import (
	"context"
	"errors"
	"io"
	"net"
	"os/exec"

	"golang.org/x/crypto/ssh"
)

type runner interface {
	run(ctx context.Context, input io.Reader, output io.Writer, arguments []string) (errorOutput string, err error)
	start(ctx context.Context, input io.Reader, arguments []string, output io.Writer, onCancel func()) (wait func() error, err error)
	dial(ctx context.Context, address string) (net.Conn, error)
	installed() bool
	close()
}

func exitCodeOf(err error) int {
	if err == nil {
		return 0
	}
	var localExit *exec.ExitError
	if errors.As(err, &localExit) {
		return localExit.ExitCode()
	}
	var remoteExit *ssh.ExitError
	if errors.As(err, &remoteExit) {
		return remoteExit.ExitStatus()
	}
	return -1
}
