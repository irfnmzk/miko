package server

import (
	"strings"
	"testing"
)

func TestPageThemeStyleCoversEveryToken(t *testing.T) {
	for _, theme := range []string{"dark", "light"} {
		style, found := pageThemeStyle(theme)
		if !found {
			t.Fatalf("expected a style for %s", theme)
		}
		for _, name := range []string{"color-scheme:" + theme, "--background:", "--foreground:", "--card:", "--muted:", "--muted-foreground:", "--border:", "--primary:", "--radius:", "--font-sans:", "--font-mono:", "--chart-1:", "--chart-5:"} {
			if !strings.Contains(style, name) {
				t.Fatalf("%s style misses %s: %s", theme, name, style)
			}
		}
	}
	if _, found := pageThemeStyle("sepia"); found {
		t.Fatal("expected an unknown theme to be refused")
	}
}

func TestInjectPageThemePutsTheStyleFirstInTheHead(t *testing.T) {
	cases := map[string]string{
		`<!doctype html><html lang="en"><head><title>x</title></head></html>`: `<!doctype html><html lang="en"><head>S<title>x</title></head></html>`,
		`<HTML><HEAD class="a"></HEAD><header></header></HTML>`:               `<HTML><HEAD class="a">S</HEAD><header></header></HTML>`,
		`<html><body>hi</body></html>`:                                        `<html>S<body>hi</body></html>`,
		`<!DOCTYPE html><header>hi</header>`:                                  `<!DOCTYPE html>S<header>hi</header>`,
		`<p>hi</p>`:                                                           `S<p>hi</p>`,
	}
	for input, want := range cases {
		if got := string(injectPageTheme([]byte(input), "S")); got != want {
			t.Fatalf("inject %q: got %q, want %q", input, got, want)
		}
	}
}
