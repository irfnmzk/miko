package antigravity

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/console"
	"github.com/irfnmzk/miko/internal/harness"
)

const (
	catalogLifetime     = 30 * time.Minute
	catalogRetry        = time.Minute
	effortLabel         = "Thinking"
	defaultEffort       = "high"
	notSignedInTemplate = "Sign in to Antigravity: run %s."
	notInstalledFormat  = "Install Antigravity: %s"
)

var effortLevels = []string{"low", "medium", "high", "xhigh"}

type catalogCache struct {
	mutex   sync.Mutex
	catalog *harness.Catalog
	readAt  time.Time
}

func (antigravity *Antigravity) Catalog(ctx context.Context) harness.Catalog {
	antigravity.catalog.mutex.Lock()
	defer antigravity.catalog.mutex.Unlock()
	if cached := antigravity.catalog.catalog; cached != nil && antigravity.options.Now().Sub(antigravity.catalog.readAt) < catalogAge(*cached) {
		return *cached
	}
	read := antigravity.readCatalog(ctx)
	antigravity.catalog.catalog = &read
	antigravity.catalog.readAt = antigravity.options.Now()
	return read
}

func catalogAge(catalog harness.Catalog) time.Duration {
	if catalog.Available {
		return catalogLifetime
	}
	return catalogRetry
}

func (antigravity *Antigravity) readCatalog(ctx context.Context) harness.Catalog {
	catalog := harness.Catalog{ID: harnessID, Name: harnessName, Models: []harness.Model{}, SlashCommands: []harness.SlashCommand{}}
	readiness := antigravity.Readiness(ctx)
	if !readiness.Installed {
		catalog.Problem = fmt.Sprintf(notInstalledFormat, readiness.InstallCommand)
		return catalog
	}
	if !readiness.SignedIn {
		catalog.Problem = fmt.Sprintf(notSignedInTemplate, readiness.SignInCommand)
		return catalog
	}
	output, err := antigravity.run(ctx, "models")
	if err != nil {
		catalog.Problem = fmt.Sprintf("list antigravity's models: %v", err)
		return catalog
	}
	catalog.Models = modelsOf(output)
	catalog.Available = len(catalog.Models) > 0
	if !catalog.Available {
		catalog.Problem = "Antigravity lists no models."
	}
	return catalog
}

func (antigravity *Antigravity) run(ctx context.Context, arguments ...string) ([]byte, error) {
	command, _ := antigravity.command()
	runCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	run := exec.CommandContext(runCtx, command, arguments...)
	run.Env = antigravity.environment()
	console.HideWindow(run)
	return run.Output()
}

type modelFamily struct {
	id      string
	name    string
	efforts []string
}

func modelsOf(output []byte) []harness.Model {
	families := []*modelFamily{}
	byID := map[string]*modelFamily{}
	lines := bufio.NewScanner(bytes.NewReader(output))
	for lines.Scan() {
		id, name, found := strings.Cut(strings.TrimSpace(lines.Text()), "\t")
		if !found {
			continue
		}
		familyID, effort := splitEffort(id)
		family, known := byID[familyID]
		if !known {
			family = &modelFamily{id: familyID, name: familyName(name)}
			byID[familyID] = family
			families = append(families, family)
		}
		if effort != "" {
			family.efforts = append(family.efforts, effort)
		}
	}
	models := []harness.Model{}
	for index, family := range families {
		models = append(models, harness.Model{ID: family.id, Name: family.name, IsDefault: index == 0, Images: true, Options: effortOptions(family.efforts)})
	}
	return models
}

func splitEffort(id string) (string, string) {
	for _, level := range effortLevels {
		if family, found := strings.CutSuffix(id, "-"+level); found {
			return family, level
		}
	}
	return id, ""
}

func familyName(name string) string {
	if open := strings.LastIndex(name, " ("); open > 0 && strings.HasSuffix(name, ")") {
		return name[:open]
	}
	return name
}

func effortOptions(listed []string) []harness.Option {
	if len(listed) == 0 {
		return nil
	}
	offered := map[string]bool{}
	for _, level := range listed {
		offered[level] = true
	}
	choices := []harness.Choice{}
	for _, level := range effortLevels {
		if offered[level] {
			choices = append(choices, harness.Choice{ID: level, Label: effortName(level), IsDefault: level == defaultEffort})
		}
	}
	return []harness.Option{{ID: effortConfigID, Label: effortLabel, Choices: choices}}
}

func effortName(level string) string {
	if level == "xhigh" {
		return "Extra high"
	}
	return strings.ToUpper(level[:1]) + level[1:]
}
