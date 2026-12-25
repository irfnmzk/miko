package acp

import (
	"io"
)

func Attach(input io.Writer, output io.Reader, stop func(), handler Handler) *Process {
	process := &Process{Connection: NewConnection(input, handler), exited: make(chan struct{}), stop: stop}
	go func() {
		process.Connection.Serve(output)
		stop()
		close(process.exited)
	}()
	return process
}
