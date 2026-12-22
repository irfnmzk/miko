package machinetools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

func servedFor(machine harness.Machine) *Served {
	return NewServed(ServedOptions{URL: "http://127.0.0.1:1/mcp", Machines: func(context.Context, string) (harness.Machine, error) { return machine, nil }})
}

func tokenOf(server harness.ToolServer) string {
	return strings.TrimPrefix(server.Headers[0].Value, "Bearer ")
}

func TestASessionsTokenReachesTheComputerToolsInItsFolder(t *testing.T) {
	machine := newMemoryMachine()
	machine.files["/home/bot/notes.md"] = "hello"
	served := servedFor(machine)
	server := served.ToolServer(Session{ID: "s1", Cwd: "/home/bot"})

	toolbox, found := served.Resolve(tokenOf(server))
	if !found || len(toolbox.Tools()) != 4 {
		t.Fatalf("toolbox found %v with %d tools", found, len(toolbox.Tools()))
	}
	result, err := toolbox.Call(context.Background(), Read, json.RawMessage(`{"path":"notes.md"}`))

	if err != nil || result.Text != "hello" {
		t.Fatalf("read gave %q, %v", result.Text, err)
	}
}

func TestAFailedToolIsAnErrorForTheModel(t *testing.T) {
	served := servedFor(newMemoryMachine())
	toolbox, _ := served.Resolve(tokenOf(served.ToolServer(Session{ID: "s1", Cwd: "/home/bot"})))

	_, err := toolbox.Call(context.Background(), Read, json.RawMessage(`{"path":"missing.md"}`))

	if err == nil {
		t.Fatal("expected reading a missing file to fail")
	}
}

func TestAForgottenSessionsTokenNoLongerWorks(t *testing.T) {
	served := servedFor(newMemoryMachine())
	token := tokenOf(served.ToolServer(Session{ID: "s1"}))

	served.Forget("s1")

	if _, found := served.Resolve(token); found {
		t.Fatal("expected the token to stop working")
	}
	if _, found := served.Resolve(""); found {
		t.Fatal("expected an empty token to find nothing")
	}
}
