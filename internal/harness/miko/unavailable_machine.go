package miko

import (
	"context"
	"errors"
	"io"

	"github.com/irfnmzk/miko/internal/harness"
)

type unavailableMachine struct {
	reason string
}

func (machine unavailableMachine) ReadFile(context.Context, string) ([]byte, error) {
	return nil, errors.New(machine.reason)
}

func (machine unavailableMachine) WriteFile(context.Context, string, io.Reader) error {
	return errors.New(machine.reason)
}

func (machine unavailableMachine) Start(context.Context, harness.MachineCommand) (harness.MachineProcess, error) {
	return nil, errors.New(machine.reason)
}
