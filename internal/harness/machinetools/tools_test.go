package machinetools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func runTool(t *testing.T, machine *memoryMachine, run func(context.Context, Place, json.RawMessage) Outcome, arguments string) Outcome {
	t.Helper()
	return run(context.Background(), Place{Machine: machine, Cwd: "/home/bot"}, json.RawMessage(arguments))
}

func TestEditReplacesEveryBlockAgainstTheOriginalFile(t *testing.T) {
	machine := newMemoryMachine()
	machine.files["/home/bot/app.go"] = "one\ntwo\nthree\n"

	outcome := runTool(t, machine, runEdit, `{"path":"app.go","edits":[{"oldText":"one","newText":"1"},{"oldText":"three","newText":"3"}]}`)

	if outcome.Failed || outcome.Text != "Successfully replaced 2 block(s) in app.go." {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
	if got := machine.file("/home/bot/app.go"); got != "1\ntwo\n3\n" {
		t.Fatalf("file is %q", got)
	}
}

func TestEditMatchesSmartQuotesAndTrailingSpacesButKeepsOtherLines(t *testing.T) {
	machine := newMemoryMachine()
	machine.files["/home/bot/notes.md"] = "keep  \nsay “hello”   \nend"

	outcome := runTool(t, machine, runEdit, `{"path":"notes.md","edits":[{"oldText":"say \"hello\"","newText":"say \"bye\""}]}`)

	if outcome.Failed {
		t.Fatalf("edit failed: %s", outcome.Text)
	}
	if got := machine.file("/home/bot/notes.md"); got != "keep  \nsay \"bye\"\nend" {
		t.Fatalf("file is %q", got)
	}
}

func TestEditRefusesTextThatAppearsTwice(t *testing.T) {
	machine := newMemoryMachine()
	machine.files["/home/bot/a.txt"] = "x\nx\n"

	outcome := runTool(t, machine, runEdit, `{"path":"a.txt","edits":[{"oldText":"x","newText":"y"}]}`)

	if !outcome.Failed || !strings.HasPrefix(outcome.Text, "Found 2 occurrences of the text in a.txt.") {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
}

func TestEditRefusesOverlappingEdits(t *testing.T) {
	machine := newMemoryMachine()
	machine.files["/home/bot/a.txt"] = "abcdef"

	outcome := runTool(t, machine, runEdit, `{"path":"a.txt","edits":[{"oldText":"abcd","newText":"1"},{"oldText":"cdef","newText":"2"}]}`)

	if !outcome.Failed || !strings.Contains(outcome.Text, "overlap") {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
}

func TestEditKeepsWindowsLineEndingsAndByteOrderMark(t *testing.T) {
	machine := newMemoryMachine()
	machine.files["/home/bot/a.txt"] = byteOrderMark + "one\r\ntwo\r\n"

	outcome := runTool(t, machine, runEdit, `{"path":"a.txt","edits":[{"oldText":"one\ntwo","newText":"uno\ndos"}]}`)

	if outcome.Failed {
		t.Fatalf("edit failed: %s", outcome.Text)
	}
	if got := machine.file("/home/bot/a.txt"); got != byteOrderMark+"uno\r\ndos\r\n" {
		t.Fatalf("file is %q", got)
	}
}

func TestEditAcceptsTheOlderSingleReplacementShape(t *testing.T) {
	machine := newMemoryMachine()
	machine.files["/home/bot/a.txt"] = "old"

	outcome := runTool(t, machine, runEdit, `{"path":"a.txt","oldText":"old","newText":"new"}`)

	if outcome.Failed || machine.file("/home/bot/a.txt") != "new" {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
}

func TestReadContinuesFromAnOffsetAndSaysWhatIsLeft(t *testing.T) {
	machine := newMemoryMachine()
	machine.files["/home/bot/a.txt"] = "1\n2\n3\n4\n5"

	outcome := runTool(t, machine, runRead, `{"path":"a.txt","offset":"2","limit":2}`)

	if outcome.Text != "2\n3\n\n[2 more lines in file. Use offset=4 to continue.]" {
		t.Fatalf("read returned %q", outcome.Text)
	}
}

func TestReadRefusesAnOffsetPastTheEnd(t *testing.T) {
	machine := newMemoryMachine()
	machine.files["/home/bot/a.txt"] = "1\n2"

	outcome := runTool(t, machine, runRead, `{"path":"a.txt","offset":9}`)

	if !outcome.Failed || outcome.Text != "Offset 9 is beyond end of file (2 lines total)" {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
}

func TestReadStopsAtTwoThousandLines(t *testing.T) {
	machine := newMemoryMachine()
	machine.files["/home/bot/big.txt"] = strings.Repeat("line\n", 2500)

	outcome := runTool(t, machine, runRead, `{"path":"big.txt"}`)

	if !strings.HasSuffix(outcome.Text, "[Showing lines 1-2000 of 2501. Use offset=2001 to continue.]") {
		t.Fatalf("read ended with %q", outcome.Text[len(outcome.Text)-80:])
	}
}

func TestReadSendsImagesAsAttachments(t *testing.T) {
	machine := newMemoryMachine()
	machine.files["/home/bot/shot.png"] = "\x89PNG\r\n\x1a\n" + strings.Repeat("\x00", 32)

	outcome := runTool(t, machine, runRead, `{"path":"shot.png"}`)

	if outcome.Text != "Read image file [image/png]" || len(outcome.Images) != 1 {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
}

func TestBashReportsANonZeroExitAsAFailure(t *testing.T) {
	machine := newMemoryMachine()
	machine.run = func(string) (string, int) { return "boom\n", 2 }

	outcome := runTool(t, machine, runBash, `{"command":"make"}`)

	if !outcome.Failed || outcome.Text != "boom\n\nCommand exited with code 2" {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
}

func TestBashKeepsTheEndOfLongOutput(t *testing.T) {
	machine := newMemoryMachine()
	machine.run = func(string) (string, int) { return strings.Repeat("x\n", 3000) + "last\n", 0 }

	outcome := runTool(t, machine, runBash, `{"command":"yes"}`)

	if !containsAll(outcome.Text, "last", "[Showing lines 1002-3001 of 3001.") {
		t.Fatalf("bash returned %q", outcome.Text[len(outcome.Text)-120:])
	}
}

func TestWriteCreatesTheFileAndReportsTheDiff(t *testing.T) {
	machine := newMemoryMachine()

	outcome := runTool(t, machine, runWrite, `{"path":"/srv/new.txt","content":"hi"}`)

	if outcome.Failed || machine.file("/srv/new.txt") != "hi" || len(outcome.Diffs) != 1 {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
}

func TestMissingRequiredArgumentsAreExplainedToTheModel(t *testing.T) {
	outcome := runTool(t, newMemoryMachine(), runWrite, `{"path":"a.txt"}`)

	if !outcome.Failed || !containsAll(outcome.Text, `Validation failed for tool "write"`, "content: must have required property 'content'", "Received arguments:") {
		t.Fatalf("unexpected outcome: %+v", outcome)
	}
}
