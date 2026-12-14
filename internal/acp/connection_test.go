package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

type recordingHandler struct {
	mutex         sync.Mutex
	notifications []string
	answer        any
}

func (handler *recordingHandler) HandleNotification(method string, params json.RawMessage) {
	handler.mutex.Lock()
	defer handler.mutex.Unlock()
	handler.notifications = append(handler.notifications, method+" "+string(params))
}

func (handler *recordingHandler) HandleRequest(ctx context.Context, method string, params json.RawMessage) (any, error) {
	return handler.answer, nil
}

func (handler *recordingHandler) seen() []string {
	handler.mutex.Lock()
	defer handler.mutex.Unlock()
	return append([]string{}, handler.notifications...)
}

type fakeAgent struct {
	toClient   *io.PipeWriter
	fromClient *bufio.Reader
}

func connectToFakeAgent(t *testing.T, handler Handler) (*Connection, fakeAgent) {
	t.Helper()
	clientReads, agentWrites := io.Pipe()
	agentReads, clientWrites := io.Pipe()
	connection := NewConnection(clientWrites, handler)
	go connection.Serve(clientReads)
	t.Cleanup(func() {
		agentWrites.Close()
		clientWrites.Close()
	})
	return connection, fakeAgent{toClient: agentWrites, fromClient: bufio.NewReader(agentReads)}
}

func (agent fakeAgent) readMessage(t *testing.T) envelope {
	t.Helper()
	line, err := agent.fromClient.ReadBytes('\n')
	if err != nil {
		t.Fatalf("agent read: %v", err)
	}
	var message envelope
	if err := json.Unmarshal(line, &message); err != nil {
		t.Fatalf("agent decode %q: %v", line, err)
	}
	return message
}

func (agent fakeAgent) send(t *testing.T, line string) {
	t.Helper()
	if _, err := agent.toClient.Write([]byte(line + "\n")); err != nil {
		t.Fatalf("agent write: %v", err)
	}
}

func TestCallReturnsTheAgentsResult(t *testing.T) {
	connection, agent := connectToFakeAgent(t, &recordingHandler{})
	go func() {
		request := agent.readMessage(t)
		agent.send(t, `{"jsonrpc":"2.0","id":`+string(request.ID)+`,"result":{"sessionId":"abc"}}`)
	}()

	var result NewSessionResult
	err := connection.Call(context.Background(), MethodSessionNew, NewSessionParams{Cwd: "/tmp"}, &result)

	if err != nil || result.SessionID != "abc" {
		t.Fatalf("expected session abc, got %q and %v", result.SessionID, err)
	}
}

func TestCallReturnsTheAgentsError(t *testing.T) {
	connection, agent := connectToFakeAgent(t, &recordingHandler{})
	go func() {
		request := agent.readMessage(t)
		agent.send(t, `{"jsonrpc":"2.0","id":`+string(request.ID)+`,"error":{"code":-32602,"message":"bad cwd"}}`)
	}()

	err := connection.Call(context.Background(), MethodSessionNew, NewSessionParams{}, nil)

	var remoteError *RemoteError
	if !errors.As(err, &remoteError) || remoteError.Message != "bad cwd" {
		t.Fatalf("expected remote error bad cwd, got %v", err)
	}
}

func TestNotificationsReachTheHandlerInOrder(t *testing.T) {
	handler := &recordingHandler{}
	_, agent := connectToFakeAgent(t, handler)

	agent.send(t, `{"jsonrpc":"2.0","method":"session/update","params":{"n":1}}`)
	agent.send(t, `{"jsonrpc":"2.0","method":"session/update","params":{"n":2}}`)

	waitFor(t, func() bool { return len(handler.seen()) == 2 })
	seen := handler.seen()
	if !strings.Contains(seen[0], `"n":1`) || !strings.Contains(seen[1], `"n":2`) {
		t.Fatalf("unexpected order %v", seen)
	}
}

func TestAgentRequestsAreAnsweredWithTheHandlersResult(t *testing.T) {
	handler := &recordingHandler{answer: RequestPermissionResult{Outcome: PermissionOutcome{Outcome: "selected", OptionID: "reject_once"}}}
	_, agent := connectToFakeAgent(t, handler)

	agent.send(t, `{"jsonrpc":"2.0","id":7,"method":"session/request_permission","params":{}}`)
	response := agent.readMessage(t)

	if string(response.ID) != "7" || !strings.Contains(string(response.Result), "reject_once") {
		t.Fatalf("unexpected answer %+v", response)
	}
}

func TestARequestWithNothingToReturnIsStillAnsweredWithAResult(t *testing.T) {
	_, agent := connectToFakeAgent(t, &recordingHandler{answer: nil})

	agent.send(t, `{"jsonrpc":"2.0","id":8,"method":"fs/write_text_file","params":{}}`)
	response := agent.readMessage(t)

	if string(response.ID) != "8" || string(response.Result) != "{}" || response.Error != nil {
		t.Fatalf("expected an empty object result, got %+v", response)
	}
}

func TestCallFailsWhenTheAgentGoesAway(t *testing.T) {
	connection, agent := connectToFakeAgent(t, &recordingHandler{})
	go func() {
		agent.readMessage(t)
		agent.toClient.Close()
	}()

	err := connection.Call(context.Background(), MethodSessionNew, NewSessionParams{}, nil)

	if !errors.Is(err, ErrConnectionClosed) {
		t.Fatalf("expected ErrConnectionClosed, got %v", err)
	}
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal("condition not met in time")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
