package background

import (
	"context"
	"errors"
	"net"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

type portMachine struct {
	fakeMachine
	server *fakeProcess
	checks []*fakeProcess
}

func (machine *portMachine) Start(_ context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	if !strings.Contains(command.Line, "/dev/tcp/") {
		return machine.server, nil
	}
	check := machine.checks[0]
	machine.checks = machine.checks[1:]
	return check, nil
}

func endedProcess(exitCode int) *fakeProcess {
	process := newFakeProcess("")
	process.exit(exitCode)
	return process
}

func serverRequest(machine harness.Machine) StartRequest {
	return StartRequest{BotID: "bot-1", SessionID: "main-chat", Label: "Web app", Machine: machine, Command: harness.MachineCommand{Line: "npm run dev"}}
}

func (test *fixture) expectNoWake(t *testing.T) {
	t.Helper()
	select {
	case got := <-test.wakes:
		t.Fatalf("expected no wake, got %+v", got)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestAServerIsReadyWhenItsPortAnswers(t *testing.T) {
	test := newFixture()
	machine := &portMachine{server: newFakeProcess("listening"), checks: []*fakeProcess{endedProcess(1), endedProcess(0)}}

	result, err := test.service.StartAndAwaitReady(context.Background(), serverRequest(machine), Ready{Port: 3000, Within: 2 * time.Second})

	if err != nil || result.State != ReadyNow || !result.Job.Running || result.Output != "listening" {
		t.Fatalf("expected a ready server, got %+v, %v", result, err)
	}
}

func TestAServerIsReadyWhenItPrintsItsReadyText(t *testing.T) {
	test := newFixture()
	machine := &portMachine{server: newFakeProcess("Local: http://localhost:5173")}

	result, err := test.service.StartAndAwaitReady(context.Background(), serverRequest(machine), Ready{Text: "Local:", Within: 2 * time.Second})

	if err != nil || result.State != ReadyNow {
		t.Fatalf("expected a ready server, got %+v, %v", result, err)
	}
}

func TestAServerThatFailsBeforeItIsReadyReturnsItsOutputAndWakesNobody(t *testing.T) {
	test := newFixture()
	server := newFakeProcess("missing AUTH_SECRET")
	server.exit(1)

	result, err := test.service.StartAndAwaitReady(context.Background(), serverRequest(&portMachine{server: server}), Ready{Text: "Local:", Within: 2 * time.Second})

	if err != nil || result.State != ReadyEnded || result.Job.ExitCode != 1 || result.Output != "missing AUTH_SECRET" {
		t.Fatalf("expected the failure returned, got %+v, %v", result, err)
	}
	test.expectNoWake(t)
}

func TestAServerNotReadyInTimeKeepsRunningAndWakesTheChatWhenItEnds(t *testing.T) {
	test := newFixture()
	server := newFakeProcess("compiling")

	result, err := test.service.StartAndAwaitReady(context.Background(), serverRequest(&portMachine{server: server}), Ready{Text: "Local:", Within: 20 * time.Millisecond})

	if err != nil || result.State != ReadyLate || !result.Job.Running {
		t.Fatalf("expected a server still starting, got %+v, %v", result, err)
	}
	server.exit(1)
	if got := test.nextWake(t); !strings.Contains(got.text, "exit code 1") {
		t.Fatalf("expected the later end to wake the chat, got %+v", got)
	}
}

func TestAPortThatAlreadyAnswersIsRefusedBeforeTheServerStarts(t *testing.T) {
	test := newFixture()
	machine := &portMachine{server: newFakeProcess(""), checks: []*fakeProcess{endedProcess(0)}}

	_, err := test.service.StartAndAwaitReady(context.Background(), serverRequest(machine), Ready{Port: 3000, Within: time.Second})

	if !errors.Is(err, ErrPortTaken) || len(test.service.List("bot-1")) != 0 {
		t.Fatalf("expected the taken port refused and nothing started, got %v", err)
	}
}

func TestAMovedServerThatEndsWhileItsChatWaitsIsReturnedOnce(t *testing.T) {
	test := newFixture()
	server := newFakeProcess("missing AUTH_SECRET")
	job := test.service.Adopt("bot-1", "main-chat", "", "npm run dev", server)
	time.AfterFunc(20*time.Millisecond, func() { server.exit(1) })

	result, err := test.service.AwaitReady(context.Background(), AwaitRequest{BotID: "bot-1", SessionID: "main-chat", JobID: job.ID, Lines: 5, Ready: Ready{Text: "Local:", Within: 2 * time.Second}})

	if err != nil || result.State != ReadyEnded || result.Output != "missing AUTH_SECRET" {
		t.Fatalf("expected the end returned, got %+v, %v", result, err)
	}
	test.expectNoWake(t)
}

func TestWaitingFromAnotherChatStillWakesTheChatThatStartedTheServer(t *testing.T) {
	test := newFixture()
	server := newFakeProcess("")
	job := test.service.Adopt("bot-1", "thread-chat", "", "npm run dev", server)
	time.AfterFunc(20*time.Millisecond, func() { server.exit(1) })

	result, err := test.service.AwaitReady(context.Background(), AwaitRequest{BotID: "bot-1", SessionID: "main-chat", JobID: job.ID, Lines: 5, Ready: Ready{Text: "Local:", Within: 2 * time.Second}})

	if err != nil || result.State != ReadyEnded {
		t.Fatalf("expected the end returned, got %+v, %v", result, err)
	}
	if got := test.nextWake(t); got.sessionID != "thread-chat" {
		t.Fatalf("expected the starting chat woken, got %+v", got)
	}
}

func TestThePortCheckFindsAListeningPortInBash(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not installed")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port

	open := exec.Command(bash, "-c", portCheckLine(port, 1)).Run()
	listener.Close()
	closed := exec.Command(bash, "-c", portCheckLine(port, 2)).Run()

	if open != nil || closed == nil {
		t.Fatalf("expected the port open and then closed, got %v and %v", open, closed)
	}
}
