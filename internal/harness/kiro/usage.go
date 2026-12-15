package kiro

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const usageTimeout = 60 * time.Second

var (
	resetsPattern  = regexp.MustCompile(`resets on (\S+)`)
	creditsPattern = regexp.MustCompile(`Credits \(([\d.,]+) of ([\d.,]+) covered in plan\),\s*([\d.]+)%`)
)

func (kiro *Kiro) Usage(ctx context.Context) (harness.Usage, error) {
	command, found := kiro.command()
	if !found {
		return harness.Usage{}, errors.New("kiro-cli is not installed")
	}
	folder, err := os.MkdirTemp("", "miko-kiro-usage-")
	if err != nil {
		return harness.Usage{}, fmt.Errorf("make a folder for kiro usage: %w", err)
	}
	defer os.RemoveAll(folder)
	ctx, cancel := context.WithTimeout(ctx, usageTimeout)
	defer cancel()
	run := exec.CommandContext(ctx, command, "chat", "--no-interactive", "--trust-tools=", "--trust-workspace", "/usage")
	run.Dir = folder
	output, err := run.CombinedOutput()
	if err != nil {
		return harness.Usage{}, fmt.Errorf("kiro could not show usage: %w", err)
	}
	return parseUsage(string(output))
}

func parseUsage(output string) (harness.Usage, error) {
	usage := harness.Usage{Details: []string{}}
	credits := false
	for _, line := range strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "":
		case strings.HasPrefix(line, "Estimated Usage"):
			usage.ResetsOn, usage.Plan = readUsageTitle(line)
		case creditsPattern.MatchString(line):
			usage.Used, usage.Included, usage.Percent = readCredits(line)
			credits = true
		default:
			usage.Details = append(usage.Details, line)
		}
	}
	if !credits {
		return harness.Usage{}, fmt.Errorf("kiro's usage had no credits line: %q", firstLine(output))
	}
	return usage, nil
}

func readUsageTitle(line string) (string, string) {
	resetsOn := ""
	if match := resetsPattern.FindStringSubmatch(line); match != nil {
		resetsOn = match[1]
	}
	parts := strings.Split(line, "|")
	plan := strings.TrimSpace(parts[len(parts)-1])
	if len(parts) < 2 || strings.HasPrefix(plan, "resets on") {
		plan = ""
	}
	return resetsOn, plan
}

func readCredits(line string) (float64, float64, float64) {
	match := creditsPattern.FindStringSubmatch(line)
	return readNumber(match[1]), readNumber(match[2]), readNumber(match[3])
}

func readNumber(text string) float64 {
	number, _ := strconv.ParseFloat(strings.ReplaceAll(text, ",", ""), 64)
	return number
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return line
}

func (kiro *Kiro) Name() string {
	return harnessName
}
