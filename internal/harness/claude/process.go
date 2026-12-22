package claude

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/processtree"
)

const (
	stopGrace      = 3 * time.Second
	controlTimeout = 30 * time.Second
	problemBytes   = 2048
)

var errProcessExited = errors.New("claude stopped")

type launch struct {
	command     string
	arguments   []string
	directory   string
	environment []string
	logs        io.Writer
	deliver     func(streamMessage)
}

type cliProcess struct {
	command  *exec.Cmd
	input    io.WriteCloser
	writing  sync.Mutex
	exited   chan struct{}
	stderr   *tailBuffer
	controls sync.Mutex
	next     int
	waiting  map[string]chan controlResponse
}

func startProcess(start launch) (*cliProcess, error) {
	command := exec.Command(start.command, start.arguments...)
	command.Dir = start.directory
	command.Env = start.environment
	processtree.Prepare(command)
	stderr := newTailBuffer(problemBytes)
	command.Stderr = io.MultiWriter(stderr, start.logs)
	input, err := command.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open stdin of claude: %w", err)
	}
	output, err := command.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open stdout of claude: %w", err)
	}
	if err := command.Start(); err != nil {
		return nil, fmt.Errorf("start claude: %w", err)
	}
	process := &cliProcess{command: command, input: input, exited: make(chan struct{}), stderr: stderr, waiting: map[string]chan controlResponse{}}
	go process.read(output, start.deliver)
	return process, nil
}

func (process *cliProcess) read(output io.Reader, deliver func(streamMessage)) {
	reader := bufio.NewReaderSize(output, 1<<20)
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			process.dispatch(line, deliver)
		}
		if err != nil {
			break
		}
	}
	process.command.Wait()
	process.failControls()
	close(process.exited)
}

func (process *cliProcess) dispatch(line []byte, deliver func(streamMessage)) {
	var message streamMessage
	if json.Unmarshal(line, &message) != nil {
		return
	}
	if message.Type == typeControlResponse {
		process.answerControl(message.Response)
		return
	}
	deliver(message)
}

func (process *cliProcess) send(value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode message for claude: %w", err)
	}
	process.writing.Lock()
	defer process.writing.Unlock()
	if _, err := process.input.Write(append(encoded, '\n')); err != nil {
		return fmt.Errorf("write to claude: %w", err)
	}
	return nil
}

func (process *cliProcess) control(ctx context.Context, request map[string]any) (controlResponse, error) {
	id, answer := process.register()
	defer process.unregister(id)
	if err := process.send(controlRequest{Type: "control_request", RequestID: id, Request: request}); err != nil {
		return controlResponse{}, err
	}
	timer := time.NewTimer(controlTimeout)
	defer timer.Stop()
	select {
	case response, open := <-answer:
		if !open {
			return controlResponse{}, errProcessExited
		}
		if response.Subtype != subtypeSuccess {
			return response, fmt.Errorf("claude refused %v: %s", request["subtype"], response.Error)
		}
		return response, nil
	case <-timer.C:
		return controlResponse{}, fmt.Errorf("claude did not answer %v", request["subtype"])
	case <-ctx.Done():
		return controlResponse{}, ctx.Err()
	}
}

func (process *cliProcess) register() (string, chan controlResponse) {
	process.controls.Lock()
	defer process.controls.Unlock()
	process.next++
	id := "miko-" + strconv.Itoa(process.next)
	answer := make(chan controlResponse, 1)
	process.waiting[id] = answer
	return id, answer
}

func (process *cliProcess) unregister(id string) {
	process.controls.Lock()
	defer process.controls.Unlock()
	delete(process.waiting, id)
}

func (process *cliProcess) answerControl(raw json.RawMessage) {
	var response controlResponse
	if json.Unmarshal(raw, &response) != nil {
		return
	}
	process.controls.Lock()
	defer process.controls.Unlock()
	if answer, found := process.waiting[response.RequestID]; found {
		answer <- response
		delete(process.waiting, response.RequestID)
	}
}

func (process *cliProcess) failControls() {
	process.controls.Lock()
	defer process.controls.Unlock()
	for id, answer := range process.waiting {
		close(answer)
		delete(process.waiting, id)
	}
}

func (process *cliProcess) alive() bool {
	select {
	case <-process.exited:
		return false
	default:
		return true
	}
}

func (process *cliProcess) problem() string {
	return process.stderr.String()
}

func (process *cliProcess) stop(ctx context.Context) {
	process.input.Close()
	processtree.Interrupt(process.command)
	select {
	case <-process.exited:
		return
	case <-time.After(stopGrace):
	case <-ctx.Done():
	}
	processtree.Kill(process.command)
	<-process.exited
}

type tailBuffer struct {
	mutex sync.Mutex
	limit int
	data  []byte
}

func newTailBuffer(limit int) *tailBuffer {
	return &tailBuffer{limit: limit}
}

func (buffer *tailBuffer) Write(data []byte) (int, error) {
	buffer.mutex.Lock()
	defer buffer.mutex.Unlock()
	buffer.data = append(buffer.data, data...)
	if len(buffer.data) > buffer.limit {
		buffer.data = buffer.data[len(buffer.data)-buffer.limit:]
	}
	return len(data), nil
}

func (buffer *tailBuffer) String() string {
	buffer.mutex.Lock()
	defer buffer.mutex.Unlock()
	return string(buffer.data)
}
