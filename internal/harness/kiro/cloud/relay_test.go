package cloud

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/irfnmzk/miko/internal/computer"
)

func startLocalRelay(t *testing.T, address string) (int, *computer.Pipe, chan struct{}) {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("the relay runs on python3")
	}
	command := exec.CommandContext(t.Context(), python, "-c", relayScript)
	input, _ := command.StdinPipe()
	output, _ := command.StdoutPipe()
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	pipe := computer.NewPipe(input, output, func() {})
	t.Cleanup(func() {
		pipe.Close()
		command.Wait()
	})
	ended := make(chan struct{})
	port, err := startRelay(pipe, address, ended)
	if err != nil {
		t.Fatal(err)
	}
	return port, pipe, ended
}

func TestRelayCarriesSeveralRequestsAtOnce(t *testing.T) {
	large := bytes.Repeat([]byte("0123456789"), 50000)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		fmt.Fprintf(writer, "%s %s ", request.Header.Get("Authorization"), body)
		writer.Write(large)
	}))
	t.Cleanup(server.Close)
	port, _, _ := startLocalRelay(t, strings.TrimPrefix(server.URL, "http://"))

	var asking sync.WaitGroup
	for number := range 5 {
		asking.Go(func() {
			request, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("http://127.0.0.1:%d/mcp", port), strings.NewReader(fmt.Sprint("question ", number)))
			request.Header.Set("Authorization", "Bearer token")
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				t.Error(err)
				return
			}
			defer response.Body.Close()
			answer, err := io.ReadAll(response.Body)
			if err != nil || string(answer) != fmt.Sprintf("Bearer token question %d %s", number, large) {
				t.Errorf("request %d got %d bytes, %v", number, len(answer), err)
			}
		})
	}
	asking.Wait()
}

func TestRelayClosesARequestThatNothingAnswers(t *testing.T) {
	port, _, _ := startLocalRelay(t, "127.0.0.1:1")
	if _, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/mcp", port)); err == nil {
		t.Fatal("expected the request to fail")
	}
}

func TestRelayReportsItsEnd(t *testing.T) {
	_, pipe, ended := startLocalRelay(t, "127.0.0.1:1")
	pipe.Close()
	<-ended
}
