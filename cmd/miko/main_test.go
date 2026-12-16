package main

import "testing"

func TestAnEnvironmentVariableSetsADefault(t *testing.T) {
	t.Setenv("MIKO_LISTEN", "0.0.0.0:7420")
	if got := environmentOr("MIKO_LISTEN", "127.0.0.1:7420"); got != "0.0.0.0:7420" {
		t.Fatalf("got %q", got)
	}
}

func TestAnEmptyEnvironmentVariableKeepsTheFallback(t *testing.T) {
	t.Setenv("MIKO_LISTEN", "")
	if got := environmentOr("MIKO_LISTEN", "127.0.0.1:7420"); got != "127.0.0.1:7420" {
		t.Fatalf("got %q", got)
	}
}
