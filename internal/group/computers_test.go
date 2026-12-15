package group

import (
	"context"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/irfnmzk/miko/internal/harness"
)

type fakeComputer struct {
	mutex sync.Mutex
	files map[string]string
}

func (computer *fakeComputer) ReadFile(_ context.Context, path string) ([]byte, error) {
	computer.mutex.Lock()
	defer computer.mutex.Unlock()
	content, found := computer.files[path]
	if !found {
		return nil, harness.ErrFileNotFound
	}
	return []byte(content), nil
}

func (computer *fakeComputer) WriteFile(_ context.Context, path string, content io.Reader) error {
	data, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	computer.mutex.Lock()
	defer computer.mutex.Unlock()
	computer.files[path] = string(data)
	return nil
}

func (computer *fakeComputer) Start(_ context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	name, _ := strings.CutPrefix(command.Line, "stat -c %s -- ")
	computer.mutex.Lock()
	defer computer.mutex.Unlock()
	content, found := computer.files[filepath.Join(command.Directory, strings.Trim(name, "'"))]
	if !found {
		return statResult{exitCode: 1}, nil
	}
	return statResult{output: strconv.Itoa(len(content))}, nil
}

func (computer *fakeComputer) has(fragment string, content string) bool {
	computer.mutex.Lock()
	defer computer.mutex.Unlock()
	for path, found := range computer.files {
		if strings.Contains(path, fragment) && found == content {
			return true
		}
	}
	return false
}

type statResult struct {
	output   string
	exitCode int
}

func (result statResult) Output() []byte { return []byte(result.output) }

func (result statResult) Done() <-chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}

func (result statResult) ExitCode() int { return result.exitCode }

func (result statResult) Kill() {}

func TestAFileABotPostsReachesAnotherBotOnAnotherComputer(t *testing.T) {
	computers := map[string]*fakeComputer{"bot-writer": {files: map[string]string{}}, "bot-researcher": {files: map[string]string{}}}
	test := newFixtureWithComputers(t, func(botID string) harness.Machine { return computers[botID] })
	writer, researcher := test.addBot(t, "Writer"), test.addBot(t, "Researcher")
	group := test.addGroup(t, writer, researcher)
	researcherChat, _ := test.store.Session(context.Background(), researcher.SessionID)
	computers["bot-researcher"].files[filepath.Join(researcherChat.Cwd, "shot.png")] = "png bytes"
	test.harness.onPrompt = func(harnessSessionID string, prompt string) {
		if test.botOfHarnessSession(t, harnessSessionID) == researcher.ID && strings.Contains(prompt, "compare") {
			test.groups.SendToChat(context.Background(), researcher.ID, group.ID, "@Writer here is the screenshot", []string{"shot.png"})
		}
	}

	test.send(t, group, "@researcher compare pricing")
	test.waitIdle(t, writer, researcher)

	prompts := test.promptsOf(t, writer)
	if len(prompts) == 0 || !strings.Contains(prompts[len(prompts)-1], "Attached files:\n- attachments/") || !strings.Contains(prompts[len(prompts)-1], "/shot.png (image/png") {
		t.Fatalf("expected the writer told where its copy is, got %v", prompts)
	}
	if !computers["bot-writer"].has("/attachments/", "png bytes") {
		t.Fatalf("expected the file copied onto the writer's computer, got %v", computers["bot-writer"].files)
	}
}
