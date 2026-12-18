package kiro

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
)

type fakeMachine struct {
	mutex     sync.Mutex
	files     map[string]string
	commands  []harness.MachineCommand
	processes []*fakeProcess
}

func newFakeMachine() *fakeMachine {
	return &fakeMachine{files: map[string]string{}}
}

func (machine *fakeMachine) ReadFile(_ context.Context, path string) ([]byte, error) {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	content, found := machine.files[path]
	if !found {
		return nil, harness.ErrFileNotFound
	}
	return []byte(content), nil
}

func (machine *fakeMachine) WriteFile(_ context.Context, path string, content io.Reader) error {
	data, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	machine.files[path] = string(data)
	return nil
}

func (machine *fakeMachine) Start(_ context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	machine.commands = append(machine.commands, command)
	process := &fakeProcess{output: "output of " + command.Line, done: make(chan struct{})}
	machine.processes = append(machine.processes, process)
	return process, nil
}

type fakeProcess struct {
	output   string
	exitCode int
	done     chan struct{}
	finish   sync.Once
	killed   bool
}

func (process *fakeProcess) Output() []byte        { return []byte(process.output) }
func (process *fakeProcess) Done() <-chan struct{} { return process.done }
func (process *fakeProcess) ExitCode() int         { return process.exitCode }
func (process *fakeProcess) Kill() {
	process.finish.Do(func() {
		process.killed = true
		process.exitCode = 137
		close(process.done)
	})
}
func (process *fakeProcess) exit(code int) {
	process.finish.Do(func() {
		process.exitCode = code
		close(process.done)
	})
}

func request(t *testing.T, kiro *Kiro, method string, params any) json.RawMessage {
	t.Helper()
	encoded, _ := json.Marshal(params)
	result, err := kiro.HandleRequest(context.Background(), method, encoded)
	if err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	reply, _ := json.Marshal(result)
	return reply
}

func TestFileReadsAndWritesGoToTheMachine(t *testing.T) {
	machine := newFakeMachine()
	kiro := New(Options{Machines: machineFinder(machine)})

	request(t, kiro, acp.MethodWriteTextFile, acp.WriteTextFileParams{Path: "/bots/a/home/notes.md", Content: "one\ntwo\nthree\n"})
	reply := request(t, kiro, acp.MethodReadTextFile, acp.ReadTextFileParams{Path: "/bots/a/home/notes.md", Line: 2, Limit: 1})

	if machine.files["/bots/a/home/notes.md"] != "one\ntwo\nthree\n" {
		t.Fatalf("file was not written to the machine: %q", machine.files)
	}
	if string(reply) != `{"content":"two\n"}` {
		t.Fatalf("expected only the second line, got %s", reply)
	}
}

func TestReadingAMissingFileFails(t *testing.T) {
	kiro := New(Options{Machines: machineFinder(newFakeMachine())})
	encoded, _ := json.Marshal(acp.ReadTextFileParams{Path: "/nowhere.txt"})

	_, err := kiro.HandleRequest(context.Background(), acp.MethodReadTextFile, encoded)

	if !errors.Is(err, harness.ErrFileNotFound) {
		t.Fatalf("expected file not found, got %v", err)
	}
}

func TestATerminalRunsOnTheMachineUntilItExits(t *testing.T) {
	machine := newFakeMachine()
	kiro := New(Options{Machines: machineFinder(machine)})

	created := request(t, kiro, acp.MethodTerminalCreate, acp.CreateTerminalParams{
		Command: "git", Args: []string{"commit", "-m", "it's done"}, Cwd: "/bots/a/home",
		Env: []acp.EnvVariable{{Name: "KIRO_SESSION_ID", Value: "s1"}}, OutputByteLimit: 6,
	})
	var terminal acp.CreateTerminalResult
	json.Unmarshal(created, &terminal)
	running := request(t, kiro, acp.MethodTerminalOutput, acp.TerminalParams{TerminalID: terminal.TerminalID})
	machine.processes[0].exit(3)
	waited := request(t, kiro, acp.MethodTerminalWait, acp.TerminalParams{TerminalID: terminal.TerminalID})
	finished := request(t, kiro, acp.MethodTerminalOutput, acp.TerminalParams{TerminalID: terminal.TerminalID})

	command := machine.commands[0]
	if command.Line != `git 'commit' '-m' 'it'\''s done'` || command.Directory != "/bots/a/home" || command.Environment[0] != "KIRO_SESSION_ID=s1" {
		t.Fatalf("unexpected command %+v", command)
	}
	if string(running) != `{"output":" done'","truncated":true}` {
		t.Fatalf("expected the last 6 bytes and no exit status while running, got %s", running)
	}
	if string(waited) != `{"exitCode":3,"signal":null}` || !strings.Contains(string(finished), `"exitStatus":{"exitCode":3`) {
		t.Fatalf("expected exit code 3, got %s and %s", waited, finished)
	}
}

func TestTruncatedOutputNeverSplitsACharacter(t *testing.T) {
	output, truncated := tail([]byte("ab€cd"), 4)

	if string(output) != "cd" || !truncated {
		t.Fatalf("expected the cut to move past the split euro sign, got %q", output)
	}
}

func TestReleasingATerminalKillsItsCommand(t *testing.T) {
	machine := newFakeMachine()
	kiro := New(Options{Machines: machineFinder(machine)})
	created := request(t, kiro, acp.MethodTerminalCreate, acp.CreateTerminalParams{Command: "sleep 600"})
	var terminal acp.CreateTerminalResult
	json.Unmarshal(created, &terminal)

	request(t, kiro, acp.MethodTerminalRelease, acp.TerminalParams{TerminalID: terminal.TerminalID})

	if !machine.processes[0].killed {
		t.Fatal("expected the command to be killed")
	}
	encoded, _ := json.Marshal(acp.TerminalParams{TerminalID: terminal.TerminalID})
	if _, err := kiro.HandleRequest(context.Background(), acp.MethodTerminalOutput, encoded); err == nil {
		t.Fatal("expected a released terminal to be gone")
	}
}

func TestStoppingATurnKillsOnlyThatSessionsCommands(t *testing.T) {
	machine := newFakeMachine()
	kiro := New(Options{Machines: machineFinder(machine)})
	request(t, kiro, acp.MethodTerminalCreate, acp.CreateTerminalParams{SessionID: "stopped", Command: "sleep 300"})
	request(t, kiro, acp.MethodTerminalCreate, acp.CreateTerminalParams{SessionID: "other", Command: "sleep 300"})

	kiro.Cancel("stopped")

	if !machine.processes[0].killed || machine.processes[1].killed {
		t.Fatalf("expected only the stopped session's command killed, got %v and %v", machine.processes[0].killed, machine.processes[1].killed)
	}
}

func TestTheMachineAnswersThatItsShellIsBashWhenNothingSaysOtherwise(t *testing.T) {
	kiro := New(Options{Machines: machineFinder(newFakeMachine())})

	reply := request(t, kiro, methodShellType, map[string]string{"sessionId": "s1"})

	if string(reply) != `{"shellType":"bash"}` {
		t.Fatalf("unexpected reply %s", reply)
	}
}

func TestAPowerShellCommandWrappedByKiroRunsItsScriptAsIs(t *testing.T) {
	line := commandLine("powershell.exe", []string{"-NoProfile", "-Command", "$c = 1; if ($c) { 'yes' }"})
	if line != "$c = 1; if ($c) { 'yes' }" {
		t.Fatalf("line = %q", line)
	}
}

func TestWithoutAMachineFileRequestsAreRefused(t *testing.T) {
	kiro := New(Options{})

	_, err := kiro.HandleRequest(context.Background(), acp.MethodReadTextFile, json.RawMessage(`{"path":"/etc/hostname"}`))

	if err == nil {
		t.Fatal("expected the request to be refused")
	}
}

func TestKiroIsToldItMayUseTheMachineOnlyWhenOneIsGiven(t *testing.T) {
	t.Setenv(fakeAgentVariable, "1")
	for _, machine := range []harness.Machine{nil, newFakeMachine()} {
		logs := &lockedBuffer{}
		options := Options{Command: os.Args[0], Arguments: []string{}, Logs: logs}
		if machine != nil {
			options.Machines = machineFinder(machine)
		}
		kiro := New(options)
		if _, err := kiro.NewSession(context.Background(), harness.Setup{Cwd: t.TempDir()}); err != nil {
			t.Fatalf("new session: %v", err)
		}
		kiro.Close(context.Background())

		advertised := strings.Contains(logs.String(), `"fs":{"readTextFile":true,"writeTextFile":true},"terminal":true`)
		if advertised != (machine != nil) {
			t.Fatalf("machine given: %v, capabilities advertised: %v (%s)", machine != nil, advertised, logs.String())
		}
	}
}

func machineFinder(machine harness.Machine) harness.MachineFinder {
	return func(context.Context, string) (harness.Machine, error) { return machine, nil }
}
