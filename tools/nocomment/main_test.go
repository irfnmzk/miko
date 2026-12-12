package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestGoCommentsAreFoundButDirectivesAreAllowed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.go")
	source := "//go:build unix\n\npackage sample\n\n// explains too much\nvar value = \"// not a comment\"\n"
	os.WriteFile(path, []byte(source), 0o644)

	findings, err := scanGo(path)

	if err != nil || len(findings) != 1 || findings[0].line != 5 {
		t.Fatalf("expected one comment on line 5, got %+v and %v", findings, err)
	}
}

func TestCSSCommentsAreFoundOutsideStrings(t *testing.T) {
	source := "a { content: \"/* text */\"; }\n/* real */\nb {}\n"

	lines := cssCommentLines(source)

	if !reflect.DeepEqual(lines, []int{2}) {
		t.Fatalf("expected line 2, got %v", lines)
	}
}

func TestSQLDashCommentsAreFound(t *testing.T) {
	source := "SELECT '--not';\n-- real\nSELECT 1;\n"

	lines := sqlCommentLines(source)

	if !reflect.DeepEqual(lines, []int{2}) {
		t.Fatalf("expected line 2, got %v", lines)
	}
}

func TestLinesAfterAMultilineCommentAreCountedCorrectly(t *testing.T) {
	source := "/* one\ntwo */\na {}\n/* three */\n"

	lines := cssCommentLines(source)

	if !reflect.DeepEqual(lines, []int{1, 4}) {
		t.Fatalf("expected lines 1 and 4, got %v", lines)
	}
}
