package session

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/irfnmzk/miko/internal/files"
	"github.com/irfnmzk/miko/internal/store"
)

func postedFiles(t *testing.T, paths ...string) (fixture, *recordingMachine, store.Session, store.Item) {
	t.Helper()
	test := newFixture(t, &fakeHarness{})
	machine := &recordingMachine{files: map[string]string{}}
	test.service.options.BotMachine = machine
	chat := botChat(t, test)
	message, err := test.service.PostBotMessage(context.Background(), chat.ID, "", "here you go", paths)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	return test, machine, chat, message
}

func TestAFileABotPostedIsReadFromItsComputer(t *testing.T) {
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
