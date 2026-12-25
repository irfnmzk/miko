package acp

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/irfnmzk/miko/internal/processtree"
)

type Process struct {
	command    *exec.Cmd
	Connection *Connection
	exited     chan struct{}
	stop       func()
}

func StartProcess(name string, arguments []string, directory string, environment []string, handler Handler, logs io.Writer) (*Process, error) {
	command := exec.Command(name, arguments...)
	command.Dir = directory
	if len(environment) > 0 {
		command.Env = append(os.Environ(), environment...)
	}
	return StartCommand(command, handler, logs)
}

func StartCommand(command *exec.Cmd, handler Handler, logs io.Writer) (*Process, error) {
	name := command.Path
	command.Stderr = logs
	processtree.Prepare(command)
	input, err := command.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open stdin of %s: %w", name, err)
	}
	output, err := command.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open stdout of %s: %w", name, err)
	}
	if err := command.Start(); err != nil {
		return nil, fmt.Errorf("start %s: %w", name, err)
	}
	process := &Process{
		command:    command,
		Connection: NewConnection(input, handler),
		exited:     make(chan struct{}),
	}
	go func() {
		process.Connection.Serve(output)
		command.Wait()
		close(process.exited)
	}()
	return process, nil
}

func (process *Process) Exited() <-chan struct{} {
	return process.exited
}

func (process *Process) Stop(ctx context.Context) {
	if process.stop != nil {
		process.stop()
		<-process.exited
		return
	}
	processtree.Interrupt(process.command)
	select {
	case <-process.exited:
		return
	case <-time.After(3 * time.Second):
	case <-ctx.Done():
	}
	processtree.Kill(process.command)
	<-process.exited
}
