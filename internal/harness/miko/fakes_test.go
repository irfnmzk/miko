package miko

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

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

type scriptedEndpoint struct {
	mutex    sync.Mutex
	replies  [][]string
	requests []string
	headers  []http.Header
	server   *httptest.Server
}

func newScriptedEndpoint(t *testing.T, replies ...[]string) *scriptedEndpoint {
	t.Helper()
	endpoint := &scriptedEndpoint{replies: replies}
	endpoint.server = httptest.NewServer(http.HandlerFunc(endpoint.serve))
	t.Cleanup(endpoint.server.Close)
	return endpoint
}

func (endpoint *scriptedEndpoint) serve(writer http.ResponseWriter, request *http.Request) {
	body, _ := io.ReadAll(request.Body)
	endpoint.mutex.Lock()
	endpoint.requests = append(endpoint.requests, string(body))
	endpoint.headers = append(endpoint.headers, request.Header.Clone())
	var chunks []string
	if len(endpoint.replies) > 0 {
		chunks, endpoint.replies = endpoint.replies[0], endpoint.replies[1:]
	}
	endpoint.mutex.Unlock()
	writer.Header().Set("Content-Type", "text/event-stream")
	for _, chunk := range chunks {
		fmt.Fprintf(writer, "data: %s\n\n", chunk)
	}
	fmt.Fprint(writer, "data: [DONE]\n\n")
}

func (endpoint *scriptedEndpoint) request(index int) string {
	endpoint.mutex.Lock()
	defer endpoint.mutex.Unlock()
	return endpoint.requests[index]
}

func (endpoint *scriptedEndpoint) header(index int, name string) string {
	endpoint.mutex.Lock()
	defer endpoint.mutex.Unlock()
	return endpoint.headers[index].Get(name)
}

func textChunk(text string) string {
	return fmt.Sprintf(`{"choices":[{"delta":{"content":%q}}]}`, text)
}

func finishChunk(reason string) string {
	return fmt.Sprintf(`{"choices":[{"delta":{},"finish_reason":%q}],"usage":{"prompt_tokens":1000,"completion_tokens":50,"cost":0.002}}`, reason)
}

func toolCallChunks(id string, name string, arguments string) []string {
	middle := len(arguments) / 2
	return []string{
		fmt.Sprintf(`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":%q,"function":{"name":%q,"arguments":%q}}]}}]}`, id, name, arguments[:middle]),
		fmt.Sprintf(`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":%q}}]}}]}`, arguments[middle:]),
	}
}

func containsAll(text string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(text, part) {
			return false
		}
	}
	return true
}
