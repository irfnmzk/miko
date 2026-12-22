package machinetools

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/irfnmzk/miko/internal/harness"
)

type memoryMachine struct {
	mutex    sync.Mutex
	files    map[string]string
	commands []string
	run      func(line string) (string, int)
}

func newMemoryMachine() *memoryMachine {
	return &memoryMachine{files: map[string]string{}}
}

func (machine *memoryMachine) ReadFile(_ context.Context, path string) ([]byte, error) {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	content, found := machine.files[path]
	if !found {
		return nil, fmt.Errorf("read %s: %w", path, harness.ErrFileNotFound)
	}
	return []byte(content), nil
}

func (machine *memoryMachine) WriteFile(_ context.Context, path string, content io.Reader) error {
	data, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	machine.files[path] = string(data)
	return nil
}

func (machine *memoryMachine) Start(_ context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	machine.mutex.Lock()
	machine.commands = append(machine.commands, command.Line)
	machine.mutex.Unlock()
	output, code := "", 0
	if machine.run != nil {
		output, code = machine.run(command.Line)
	}
	done := make(chan struct{})
	close(done)
	return &finishedProcess{output: output, code: code, done: done}, nil
}

func (machine *memoryMachine) file(path string) string {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	return machine.files[path]
}

type finishedProcess struct {
	output string
	code   int
	done   chan struct{}
}

func (process *finishedProcess) Output() []byte        { return []byte(process.output) }
func (process *finishedProcess) Done() <-chan struct{} { return process.done }
func (process *finishedProcess) ExitCode() int         { return process.code }
func (process *finishedProcess) Kill()                 {}

type steerSignal struct {
	mutex   sync.Mutex
	waiting []chan struct{}
}

func (signal *steerSignal) next() <-chan struct{} {
	signal.mutex.Lock()
	defer signal.mutex.Unlock()
	waiting := make(chan struct{})
	signal.waiting = append(signal.waiting, waiting)
	return waiting
}

func (signal *steerSignal) steer() {
	signal.mutex.Lock()
	defer signal.mutex.Unlock()
	for _, waiting := range signal.waiting {
		close(waiting)
	}
	signal.waiting = nil
}

func containsAll(text string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(text, part) {
			return false
		}
	}
	return true
}
