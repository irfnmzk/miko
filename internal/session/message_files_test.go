package session

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/files"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

func postedFiles(t *testing.T, paths ...string) (fixture, *recordingMachine, store.Session, store.Item) {
	t.Helper()
	test := newFixture(t, &fakeHarness{})
	machine := &recordingMachine{files: map[string]string{}}
	test.service.options.BotMachine = func(string) harness.Machine { return machine }
	chat := botChat(t, test)
	message := test.service.newItem(chat.ID, store.ItemMessage)
	message.Role = store.RoleAssistant
	message.Text = "here you go"
	message.Payload = encode(messagePayload{Files: paths})
	if err := test.service.addItem(context.Background(), message); err != nil {
		t.Fatalf("post: %v", err)
	}
	return test, machine, chat, message
}

func TestAFilePostedBeforeCopyingIsReadFromTheBotsComputer(t *testing.T) {
	test, machine, chat, message := postedFiles(t, "/home/miko/groups/team/pic.jpg", "report.csv")
	machine.files["/home/miko/groups/team/pic.jpg"] = "jpeg"
	machine.files[filepath.Join(chat.Cwd, "report.csv")] = "a,b"

	picture, pictureErr := test.service.ReadMessageFile(context.Background(), chat.ID, message.ID, 0)
	report, reportErr := test.service.ReadMessageFile(context.Background(), chat.ID, message.ID, 1)

	if pictureErr != nil || picture.Name != "pic.jpg" || string(picture.Content) != "jpeg" {
		t.Fatalf("expected the absolute file, got %+v, %v", picture, pictureErr)
	}
	if reportErr != nil || string(report.Content) != "a,b" {
		t.Fatalf("expected the file in the bot's home, got %+v, %v", report, reportErr)
	}
}

func TestOnlyPostedFilesUnderTheComputerHomeAreServed(t *testing.T) {
	test, machine, chat, message := postedFiles(t, "/etc/passwd", "../other/secret")
	machine.files["/etc/passwd"] = "root"

	_, outside := test.service.ReadMessageFile(context.Background(), chat.ID, message.ID, 0)
	_, escaping := test.service.ReadMessageFile(context.Background(), chat.ID, message.ID, 1)
	_, missing := test.service.ReadMessageFile(context.Background(), chat.ID, message.ID, 2)

	if !errors.Is(outside, files.ErrOutsideRoot) || !errors.Is(escaping, files.ErrOutsideRoot) {
		t.Fatalf("expected both paths refused, got %v and %v", outside, escaping)
	}
	if !errors.Is(missing, store.ErrNotFound) {
		t.Fatalf("expected no third file, got %v", missing)
	}
}

func TestAFileOverTheSizeLimitIsNotRead(t *testing.T) {
	test, machine, chat, message := postedFiles(t, "/home/miko/big.zip")
	machine.files["/home/miko/big.zip"] = "zip"
	machine.reportedSize = MaxMessageFileBytes + 1

	_, err := test.service.ReadMessageFile(context.Background(), chat.ID, message.ID, 0)

	if !errors.Is(err, ErrMessageFileTooLarge) {
		t.Fatalf("expected the size limit, got %v", err)
	}
}

func botWithFiles(t *testing.T) (fixture, *recordingMachine, store.Session) {
	t.Helper()
	test := newFixture(t, &fakeHarness{})
	machine := &recordingMachine{files: map[string]string{}}
	test.service.options.BotMachine = func(string) harness.Machine { return machine }
	test.service.options.AttachmentsRoot = t.TempDir()
	return test, machine, botChat(t, test)
}

func TestFilesABotPostsAreCopiedOffItsComputer(t *testing.T) {
	test, machine, chat := botWithFiles(t)
	machine.files[filepath.Join(chat.Cwd, "shot.png")] = "png"
	machine.files["/home/miko/groups/team/report.csv"] = "a,b"

	message, err := test.service.PostBotMessage(context.Background(), chat.ID, chat.BotID, "here", []string{"shot.png", "/home/miko/groups/team/report.csv"})

	if err != nil {
		t.Fatalf("post: %v", err)
	}
	attachments := APIItem(message).Attachments
	if len(attachments) != 2 || attachments[0].Name != "shot.png" || attachments[0].MimeType != "image/png" || attachments[1].Name != "report.csv" {
		t.Fatalf("expected two attachments, got %+v", attachments)
	}
	copied, _ := test.service.AttachmentFile(attachments[0].ID)
	content, _ := os.ReadFile(copied.Path)
	if string(content) != "png" {
		t.Fatalf("expected the file's bytes on the host, got %q", content)
	}
}

func TestAMissingOrTooLargeFileIsRefusedWithAReason(t *testing.T) {
	test, machine, chat := botWithFiles(t)
	missingErr := func() error {
		_, err := test.service.PostBotMessage(context.Background(), chat.ID, chat.BotID, "here", []string{"gone.png"})
		return err
	}()
	machine.files["/home/miko/big.zip"] = "zip"
	machine.reportedSize = MaxMessageFileBytes + 1
	_, largeErr := test.service.PostBotMessage(context.Background(), chat.ID, chat.BotID, "here", []string{"/home/miko/big.zip"})
	_, outsideErr := test.service.PostBotMessage(context.Background(), chat.ID, chat.BotID, "here", []string{"/etc/passwd"})

	for _, check := range []struct {
		err  error
		says string
	}{{missingErr, "was not found"}, {largeErr, "larger than 25 MB"}, {outsideErr, "outside your computer's home"}} {
		if message, isProblem := problem.Message(check.err); !isProblem || !strings.Contains(message, check.says) {
			t.Fatalf("expected %q, got %v", check.says, check.err)
		}
	}
}
