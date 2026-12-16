package main

import "testing"

func TestTheFirstSignInLinkUsesTheConfiguredAddress(t *testing.T) {
	if got := publicAddress("https://miko.example.ts.net", "0.0.0.0:7420"); got != "https://miko.example.ts.net" {
		t.Fatalf("got %q", got)
	}
}

func TestTheFirstSignInLinkPointsAtLocalhostWhenListeningOnEveryAddress(t *testing.T) {
	for _, listening := range []string{"0.0.0.0:7420", "[::]:7420"} {
		if got := publicAddress("", listening); got != "http://localhost:7420" {
			t.Fatalf("%s: got %q", listening, got)
		}
	}
}

func TestTheFirstSignInLinkKeepsALoopbackAddress(t *testing.T) {
	if got := publicAddress("", "127.0.0.1:7420"); got != "http://127.0.0.1:7420" {
		t.Fatalf("got %q", got)
	}
}
