package vault

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/session"
)

const (
	armLimit    = 30 * time.Minute
	scrubWindow = 2 * time.Hour
)

type armedBot struct {
	variables map[string]string
	files     map[string][]byte
	sessions  map[string]bool
	until     time.Time
}

func (service *Service) arm(ctx context.Context, botID string, sessionID string, secret opened) ([]string, error) {
	service.mutex.Lock()
	armed := service.armedFor(botID)
	armed.until = service.options.Now().Add(armLimit)
	armed.sessions[sessionID] = true
	names := []string{}
	for _, field := range secret.fields {
		if isReserved(field.Name) {
			continue
		}
		value := secret.values[field.Name]
		names = append(names, field.Name)
		service.remember(botID, secret.record.Name, field, value)
		if field.File {
			armed.files[field.Name] = []byte(value)
			continue
		}
		armed.variables[field.Name] = value
	}
	files := secretFiles(armed.files)
	service.mutex.Unlock()
	if len(files) == 0 || service.options.Computers.WriteFiles == nil {
		return names, nil
	}
	return names, service.options.Computers.WriteFiles(ctx, botID, files)
}

func (service *Service) armedFor(botID string) *armedBot {
	armed := service.armed[botID]
	if armed == nil || service.options.Now().After(armed.until) {
		armed = &armedBot{variables: map[string]string{}, files: map[string][]byte{}, sessions: map[string]bool{}}
		service.armed[botID] = armed
	}
	return armed
}

func secretFiles(files map[string][]byte) []computer.SecretFile {
	list := make([]computer.SecretFile, 0, len(files))
	for name, content := range files {
		list = append(list, computer.SecretFile{Name: name, Content: content})
	}
	sort.Slice(list, func(left, right int) bool { return list[left].Name < list[right].Name })
	return list
}

func (service *Service) environment(botID string) []string {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	armed := service.armed[botID]
	if armed == nil || service.options.Now().After(armed.until) {
		return nil
	}
	variables := []string{}
	for name, value := range armed.variables {
		variables = append(variables, name+"="+value)
	}
	for name := range armed.files {
		variables = append(variables, name+"="+computer.SecretFilePath(botID, name))
	}
	sort.Strings(variables)
	return variables
}

func (service *Service) disarm(ctx context.Context, botID string) {
	service.mutex.Lock()
	armed := service.armed[botID]
	delete(service.armed, botID)
	service.mutex.Unlock()
	if armed == nil || len(armed.files) == 0 || service.options.Computers.ClearFiles == nil {
		return
	}
	service.options.Computers.ClearFiles(ctx, botID)
}

func (service *Service) OnTurnFinished(ctx context.Context, finished session.FinishedTurn) {
	if finished.Session.BotID == "" {
		return
	}
	if service.lastArmingTurnEnded(finished.Session.BotID, finished.Session.ID) {
		service.disarm(ctx, finished.Session.BotID)
	}
}

func (service *Service) lastArmingTurnEnded(botID string, sessionID string) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	armed := service.armed[botID]
	if armed == nil || !armed.sessions[sessionID] {
		return false
	}
	delete(armed.sessions, sessionID)
	return len(armed.sessions) == 0
}

func armedText(secretName string, names []string, files []string) string {
	text := "Armed " + secretName + " until your turn ends: " + strings.Join(names, ", ") + pick(len(names), " is", " are") + " set in every command you run. Use them by name, like $" + names[0] + "; never print them."
	if len(files) > 0 {
		text += " " + strings.Join(files, ", ") + pick(len(files), " holds", " hold") + " the path of a file with the value."
	}
	return text
}

func pick(count int, one string, many string) string {
	if count == 1 {
		return one
	}
	return many
}
