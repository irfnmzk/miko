package antigravity

import (
	"context"
	"encoding/json"
	"runtime"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	unixInstallCommand    = "curl -fsSL https://antigravity.google/cli/install.sh | bash"
	windowsInstallCommand = "irm https://antigravity.google/cli/install.ps1 | iex"
	signInCommand         = "agy login"
	signedInPrefix        = "Signed in as "
	weeklyWindow          = "weekly"
)

type Limit struct {
	Kind        string
	Name        string
	UsedPercent float64
	ResetsAt    time.Time
}

type Status struct {
	Readiness harness.Readiness
	Plan      string
	Limits    []Limit
}

type usageAnswer struct {
	Command struct {
		Data struct {
			Groups []struct {
				Name    string `json:"name"`
				Buckets []struct {
					Name              string  `json:"name"`
					Window            string  `json:"window"`
					RemainingFraction float64 `json:"remaining_fraction"`
					ResetTime         string  `json:"reset_time"`
				} `json:"buckets"`
			} `json:"groups"`
		} `json:"data"`
	} `json:"command"`
}

func (antigravity *Antigravity) Readiness(ctx context.Context) harness.Readiness {
	readiness := harness.Readiness{Name: harnessName, InstallCommand: installCommandFor(), SignInCommand: signInCommand}
	if _, found := antigravity.command(); !found {
		return readiness
	}
	readiness.Installed = true
	output, err := antigravity.run(ctx, "login", "--status")
	if err != nil {
		return readiness
	}
	readiness.SignedIn = true
	readiness.Account = accountOf(string(output))
	return readiness
}

func accountOf(output string) string {
	for _, line := range strings.Split(output, "\n") {
		rest, found := strings.CutPrefix(strings.TrimSpace(line), signedInPrefix)
		if !found {
			continue
		}
		if open := strings.Index(rest, " ("); open > 0 {
			return rest[:open]
		}
		return strings.TrimSuffix(rest, ".")
	}
	return ""
}

func (antigravity *Antigravity) Status(ctx context.Context) Status {
	status := Status{Readiness: antigravity.Readiness(ctx), Limits: []Limit{}}
	antigravity.mutex.Lock()
	status.Plan = antigravity.tier
	antigravity.mutex.Unlock()
	if !status.Readiness.Installed || !status.Readiness.SignedIn {
		return status
	}
	output, err := antigravity.run(ctx, "usage", "--json")
	if err != nil {
		return status
	}
	status.Limits = limitsOf(output)
	return status
}

func limitsOf(output []byte) []Limit {
	var answer usageAnswer
	if json.Unmarshal(output, &answer) != nil {
		return []Limit{}
	}
	limits := []Limit{}
	for _, group := range answer.Command.Data.Groups {
		for _, bucket := range group.Buckets {
			resetsAt, _ := time.Parse(time.RFC3339, bucket.ResetTime)
			limits = append(limits, Limit{
				Kind:        windowKind(bucket.Window),
				Name:        group.Name,
				UsedPercent: (1 - bucket.RemainingFraction) * 100,
				ResetsAt:    resetsAt,
			})
		}
	}
	return limits
}

func windowKind(window string) string {
	if window == weeklyWindow {
		return "seven_day"
	}
	return window
}

func installCommandFor() string {
	if runtime.GOOS == "windows" {
		return windowsInstallCommand
	}
	return unixInstallCommand
}
