package session

import (
	"context"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
)

type recordingMachine struct {
	mutex        sync.Mutex
	files        map[string]string
	reportedSize int
}

func (machine *recordingMachine) ReadFile(_ context.Context, path string) ([]byte, error) {
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	content, found := machine.files[path]
	if !found {
		return nil, harness.ErrFileNotFound
	}
	return []byte(content), nil
}

func (machine *recordingMachine) WriteFile(_ context.Context, path string, content io.Reader) error {
	data, err := io.ReadAll(content)
	if err != nil {
		return err
	}
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	machine.files[path] = string(data)
	return nil
}

func (machine *recordingMachine) Start(_ context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	name, isStat := strings.CutPrefix(command.Line, "stat -c %s -- ")
	if !isStat {
		return nil, os.ErrInvalid
	}
	machine.mutex.Lock()
	defer machine.mutex.Unlock()
	content, found := machine.files[filepath.Join(command.Directory, strings.Trim(name, "'"))]
	if !found {
		content, found = machine.files[path.Join(command.Directory, strings.Trim(name, "'"))]
	}
	if !found {
		return finishedProcess{exitCode: 1}, nil
	}
	size := len(content)
	if machine.reportedSize > 0 {
		size = machine.reportedSize
	}
	return finishedProcess{output: strconv.Itoa(size) + "\n"}, nil
}

type finishedProcess struct {
	output   string
	exitCode int
}

func (process finishedProcess) Output() []byte { return []byte(process.output) }

func (process finishedProcess) Done() <-chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}

func (process finishedProcess) ExitCode() int { return process.exitCode }

func (process finishedProcess) Kill() {}

func upload(t *testing.T, test fixture, name string, mimeType string, content string) api.Attachment {
	t.Helper()
	attachment, err := test.service.UploadAttachment(name, mimeType, strings.NewReader(content))
	if err != nil {
		t.Fatalf("upload %s: %v", name, err)
	}
	return attachment
}

func TestAnUploadedFileKeepsItsNameTypeAndSize(t *testing.T) {
	test := newFixture(t, &fakeHarness{})

	attachment := upload(t, test, "../../report.pdf", "application/pdf; charset=binary", "pdf-bytes")
	file, err := test.service.AttachmentFile(attachment.ID)

	if err != nil || attachment.Name != "report.pdf" || attachment.MimeType != "application/pdf" || attachment.Size != 9 {
		t.Fatalf("unexpected attachment %+v (%v)", attachment, err)
	}
	if saved, _ := os.ReadFile(file.Path); string(saved) != "pdf-bytes" || filepath.Base(file.Path) != "report.pdf" {
		t.Fatalf("unexpected saved file %s: %q", file.Path, saved)
	}
}

func TestAnEmptyFileIsRefusedAndLeavesNothingBehind(t *testing.T) {
	test := newFixture(t, &fakeHarness{})

	_, err := test.service.UploadAttachment("empty.txt", "text/plain", strings.NewReader(""))

	expectProblem(t, err, "empty")
	if entries, _ := os.ReadDir(test.service.options.AttachmentsRoot); len(entries) != 0 {
		t.Fatalf("expected no leftovers, found %d entries", len(entries))
	}
}

func TestASessionPromptListsTheFileOnTheHostAndShowsTheImage(t *testing.T) {
	fake := &fakeHarness{reply: []string{"ok"}}
	test := newFixture(t, fake)
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	report := upload(t, test, "report.pdf", "application/pdf", "pdf-bytes")
	shot := upload(t, test, "shot.png", "image/png", "png-bytes")

	sent, err := test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{Text: "read these", AttachmentIDs: []string{report.ID, shot.ID}})
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	items := turnFinishes(t, test, created.ID)

	reportFile, _ := test.service.AttachmentFile(report.ID)
	if len(sent.Attachments) != 2 || len(items[0].Attachments) != 2 || items[0].Text != "read these" {
		t.Fatalf("expected both files on the user message, got %+v", items[0])
	}
	prompt := fake.prompts[0]
	if !strings.Contains(prompt.Text, "- "+reportFile.Path+" (application/pdf, 9 bytes)") {
		t.Fatalf("expected the report's host path in the prompt, got %q", prompt.Text)
	}
	if len(prompt.Images) != 1 || string(prompt.Images[0].Data) != "png-bytes" {
		t.Fatalf("expected only the image inline, got %+v", prompt.Images)
	}
}

func TestABotChatCopiesTheFileOntoTheComputer(t *testing.T) {
	fake := &fakeHarness{reply: []string{"ok"}}
	test := newFixture(t, fake)
	machine := &recordingMachine{files: map[string]string{}}
	test.service.options.BotMachine = func(string) harness.Machine { return machine }
	chat := botChat(t, test)
	report := upload(t, test, "sales data.csv", "text/csv", "a,b\n1,2\n")

	if _, err := test.service.SendMessage(context.Background(), chat.ID, api.SendMessageRequest{AttachmentIDs: []string{report.ID}}); err != nil {
		t.Fatalf("send: %v", err)
	}
	turnFinishes(t, test, chat.ID)

	relative := "attachments/" + report.ID + "/sales data.csv"
	if machine.files[filepath.Join(chat.Cwd, filepath.FromSlash(relative))] != "a,b\n1,2\n" {
		t.Fatalf("expected the file on the computer, got %v", machine.files)
	}
	if !strings.Contains(fake.prompts[0].Text, "- "+relative+" (text/csv, 8 bytes)") {
		t.Fatalf("expected the computer path in the prompt, got %q", fake.prompts[0].Text)
	}
}

func TestAMessageWithAnUnknownAttachmentIsRefused(t *testing.T) {
	test := newFixture(t, &fakeHarness{})
	created := newChat(t, test, api.SelectionRequest{})

	_, err := test.service.SendMessage(context.Background(), created.ID, api.SendMessageRequest{AttachmentIDs: []string{"0123456789abcdef01234567"}})

	expectProblem(t, err, "no longer available")
}

func TestAFreshKiroSessionHearsWhichFilesWereAttachedEarlier(t *testing.T) {
	fake := &fakeHarness{reply: []string{"ok"}}
	test := newFixture(t, fake)
	ctx := context.Background()
	created := newChat(t, test, api.SelectionRequest{})
	report := upload(t, test, "report.pdf", "application/pdf", "pdf-bytes")
	test.service.SendMessage(ctx, created.ID, api.SendMessageRequest{AttachmentIDs: []string{report.ID}})
	turnFinishes(t, test, created.ID)

	handoff := test.service.handoff(ctx, created.ID, "")

	if !strings.Contains(handoff, "User: [attached: report.pdf]") {
		t.Fatalf("expected the attachment in the handoff, got %q", handoff)
	}
}
