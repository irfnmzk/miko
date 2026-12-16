package main

import (
	"bufio"
	"strings"
	"testing"
)

func classesIn(source string) []string {
	findings, _ := scanLines("sample.tsx", bufio.NewScanner(strings.NewReader(source)))
	var classes []string
	for _, problem := range findings {
		classes = append(classes, problem.class)
	}
	return classes
}

func TestArbitraryAndLargeSizesAreFound(t *testing.T) {
	classes := classesIn(`<p className="text-[15px] text-2xl sm:text-lg text-xl" />`)

	if strings.Join(classes, " ") != "text-[15px] text-2xl text-lg text-xl" {
		t.Fatalf("expected four off-scale classes, got %v", classes)
	}
}

func TestScaleRolesColorsAndTrackingDefaultsAreAllowed(t *testing.T) {
	classes := classesIn(`<p className="text-title text-heading text-label text-2xs text-sm text-[var(--icon)] text-xl-foreground" />`)

	if len(classes) != 0 {
		t.Fatalf("expected no findings, got %v", classes)
	}
}

func TestTrackingOverridesAreFound(t *testing.T) {
	classes := classesIn(`<h1 className="text-title tracking-tight" />`)

	if strings.Join(classes, " ") != "tracking-tight" {
		t.Fatalf("expected tracking-tight, got %v", classes)
	}
}
