package desktop

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/problem"
)

const (
	reachLimit       = 3 * time.Second
	serverCheckEvery = 15 * time.Second
	missedChecksDown = 3
)

var errStillUnreachable = problem.New("Still can't reach it. miko tries again by itself.")

func serverAnswers(server string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), reachLimit)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(server, "/")+"/api/auth/status", nil)
	if err != nil {
		return false
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return false
	}
	response.Body.Close()
	return true
}

func (opened *shell) openServer(server string) string {
	if !opened.answers(server) {
		return opened.showUnreachable(server)
	}
	opened.setUnreachable("")
	return server + "/"
}

func (opened *shell) showUnreachable(server string) string {
	opened.setUnreachable(server)
	address, err := opened.openChooser()
	if err != nil {
		return server + "/"
	}
	return address
}

func (opened *shell) retryServer() error {
	server := opened.unreachableServer()
	if server == "" || !opened.answers(server) {
		return errStillUnreachable
	}
	opened.setUnreachable("")
	opened.leaveChooser(server + "/")
	return nil
}

func (opened *shell) setUnreachable(server string) {
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	opened.unreachable = server
}

func (opened *shell) unreachableServer() string {
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	return opened.unreachable
}

func (opened *shell) watchServer(every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	missed := 0
	for range ticker.C {
		server, watching := opened.watchedServer()
		if !watching || opened.answers(server) {
			missed = 0
			continue
		}
		missed++
		if missed >= missedChecksDown {
			missed = 0
			opened.navigate(opened.showUnreachable(server))
		}
	}
}

func (opened *shell) watchedServer() (string, bool) {
	if opened.unreachableServer() != "" {
		return "", false
	}
	saved, err := opened.file.read()
	if err != nil || saved.Mode != modeServer || saved.Server == "" {
		return "", false
	}
	return saved.Server, true
}
