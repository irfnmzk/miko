package computer

import (
	"context"
	"io"
	"sync"
)

type Pipe struct {
	Input  io.WriteCloser
	Output io.ReadCloser
	close  func()
	once   sync.Once
}

func NewPipe(input io.WriteCloser, output io.ReadCloser, onClose func()) *Pipe {
	return &Pipe{Input: input, Output: output, close: onClose}
}

func (pipe *Pipe) Close() {
	pipe.once.Do(func() {
		pipe.Input.Close()
		pipe.Output.Close()
		pipe.close()
	})
}

func (host *Host) Run(ctx context.Context, input io.Reader, arguments ...string) ([]byte, error) {
	return host.computer.docker(ctx, input, arguments...)
}

func (host *Host) Open(ctx context.Context, arguments ...string) (*Pipe, error) {
	if err := host.Connect(ctx); err != nil {
		return nil, err
	}
	running, stop := context.WithCancel(context.Background())
	stdin, input := io.Pipe()
	output, stdout := io.Pipe()
	wait, err := host.computer.runner.start(running, stdin, arguments, stdout, func() {})
	if err != nil {
		stop()
		return nil, host.computer.dockerProblem(err, "")
	}
	go func() {
		stdout.CloseWithError(endOf(wait()))
		stdin.Close()
		stop()
	}()
	return NewPipe(input, output, stop), nil
}

func (host *Host) Connect(ctx context.Context) error {
	remote, isRemote := host.computer.runner.(*sshRunner)
	if !isRemote {
		return nil
	}
	_, err := remote.connect(ctx)
	return err
}

func endOf(err error) error {
	if err == nil {
		return io.EOF
	}
	return err
}
