package cloud

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	fakeKiroVariable   = "MIKO_CLOUD_FAKE_KIRO"
	fakeStreamVariable = "MIKO_CLOUD_FAKE_STREAM"
	fakeTargetVariable = "MIKO_CLOUD_FAKE_TARGET"
)

func TestMain(m *testing.M) {
	if folder := os.Getenv(fakeKiroVariable); folder != "" && len(os.Args) > 1 && os.Args[1] == "chat" {
		fmt.Print(`[{"cwd":"","sessions":[{"sessionId":"box-1"},{"sessionId":"slow"}]}]`)
		return
	}
	if folder := os.Getenv(fakeKiroVariable); folder != "" {
		runFakeKiro(folder)
		return
	}
	os.Exit(m.Run())
}

func runFakeKiro(folder string) {
	lines := bufio.NewScanner(os.Stdin)
	for lines.Scan() {
		var request struct {
			ID     int64
			Method string
			Params json.RawMessage
		}
		json.Unmarshal(lines.Bytes(), &request)
		note(folder, request.Method+" "+string(request.Params))
		answer, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": request.ID, "result": fakeAnswer(folder, request.Method, string(request.Params))})
		fmt.Println(string(answer))
	}
}

func fakeAnswer(folder string, method string, params string) any {
	switch {
	case method == "session/new":
		return map[string]any{"sessionId": "box-1", "_meta": map[string]any{"executionTarget": map[string]string{"kind": os.Getenv(fakeTargetVariable)}}}
	case method == methodStartSSH && strings.Contains(params, "gone"):
		return map[string]string{"outcome": outcomeNotFound}
	case method == methodStartSSH && strings.Contains(params, "deleted"):
		return map[string]string{"outcome": outcomeNotReady}
	case method == methodStartSSH && strings.Contains(params, "slow") && strings.Count(notes(folder), "initialize") == 1:
		return map[string]string{"outcome": outcomeNotReady}
	case method == methodStartSSH && strings.Count(notes(folder), methodStartSSH) == 1:
		return map[string]string{"outcome": outcomeNotReady}
	case method == methodStartSSH:
		return map[string]string{"outcome": outcomeReady, "streamUrl": os.Getenv(fakeStreamVariable), "tokenValue": "ticket"}
	}
	return map[string]any{}
}

func note(folder string, line string) {
	file, err := os.OpenFile(filepath.Join(folder, "requests"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	fmt.Fprintln(file, line)
}

func notes(folder string) string {
	content, _ := os.ReadFile(filepath.Join(folder, "requests"))
	return string(content)
}

func newFakeSandboxes(t *testing.T) (*Sandboxes, []string, string) {
	t.Helper()
	folder := t.TempDir()
	sandboxes := NewSandboxes(Options{Command: os.Args[0], Arguments: []string{}, Directory: folder, WakeCheck: time.Millisecond, DoubtAfter: 200 * time.Millisecond})
	return sandboxes, []string{fakeKiroVariable + "=" + folder, fakeTargetVariable + "=cloud-sandbox"}, folder
}

func TestCreateAsksForACloudSession(t *testing.T) {
	sandboxes, environment, folder := newFakeSandboxes(t)
	sandboxID, err := sandboxes.Create(t.Context(), environment)
	if err != nil || sandboxID != "box-1" {
		t.Fatalf("created %q, %v", sandboxID, err)
	}
	if !strings.Contains(notes(folder), `"executionTarget":{"kind":"cloud-sandbox"}`) {
		t.Fatalf("kiro was asked %s", notes(folder))
	}
}

func TestCreateRefusesALocalSession(t *testing.T) {
	sandboxes, environment, _ := newFakeSandboxes(t)
	_, err := sandboxes.Create(t.Context(), append(environment, fakeTargetVariable+"=local"))
	if !errors.Is(err, errNotCloud) {
		t.Fatalf("got %v", err)
	}
}

func TestDialWaitsUntilTheSandboxIsAwake(t *testing.T) {
	sandboxes, environment, folder := newFakeSandboxes(t)
	endpoint := &fakeEndpoint{token: make(chan string, 1)}
	server := httptest.NewServer(endpoint)
	t.Cleanup(server.Close)
	stream := fakeStreamVariable + "=" + strings.Replace(server.URL, "http", "ws", 1)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	connection, err := sandboxes.Dial(ctx, append(environment, stream), "box-1")
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	if token := <-endpoint.token; token != "ticket" {
		t.Fatalf("token = %q", token)
	}
	if asked := strings.Count(notes(folder), methodStartSSH); asked != 2 {
		t.Fatalf("asked for access %d times", asked)
	}
}

func TestDialReportsASandboxThatIsGone(t *testing.T) {
	sandboxes, environment, _ := newFakeSandboxes(t)
	if _, err := sandboxes.Dial(t.Context(), environment, "gone"); !errors.Is(err, ErrSandboxGone) {
		t.Fatalf("got %v", err)
	}
}

func TestDeleteNamesTheSandbox(t *testing.T) {
	sandboxes, environment, folder := newFakeSandboxes(t)
	if err := sandboxes.Delete(t.Context(), environment, "box-1"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(notes(folder), `session/delete {"sessionId":"box-1"}`) {
		t.Fatalf("kiro was asked %s", notes(folder))
	}
}

func TestDialNoticesADeletedSandboxThatKiroSaysIsStillWaking(t *testing.T) {
	sandboxes, environment, _ := newFakeSandboxes(t)
	if _, err := sandboxes.Dial(t.Context(), environment, "deleted"); !errors.Is(err, ErrSandboxGone) {
		t.Fatalf("got %v", err)
	}
}

func TestDialKeepsWaitingForASlowSandboxThatStillExists(t *testing.T) {
	sandboxes, environment, _ := newFakeSandboxes(t)
	endpoint := &fakeEndpoint{token: make(chan string, 1)}
	server := httptest.NewServer(endpoint)
	t.Cleanup(server.Close)
	stream := fakeStreamVariable + "=" + strings.Replace(server.URL, "http", "ws", 1)
	connection, err := sandboxes.Dial(t.Context(), append(environment, stream), "slow")
	if err != nil {
		t.Fatal(err)
	}
	connection.Close()
}
