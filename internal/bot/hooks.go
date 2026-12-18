package bot

import (
	"context"
	"errors"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

func (service *Service) ToolServers(ctx context.Context, record store.Session) []harness.ToolServer {
	if record.BotID == "" {
		return nil
	}
	if thread, found := service.threadOfSession(ctx, record.ID); found {
		return []harness.ToolServer{service.toolServerFor(toolOwner{botID: record.BotID, threadID: thread.ID})}
	}
	if bot, err := service.options.Store.Bot(ctx, record.BotID); err == nil && bot.SessionID != record.ID {
		return []harness.ToolServer{service.toolServerFor(toolOwner{botID: record.BotID, runSessionID: record.ID})}
	}
	return []harness.ToolServer{service.toolServer(record.BotID)}
}

func (service *Service) BeforeTurn(ctx context.Context, record store.Session) {
	if record.BotID == "" {
		return
	}
	if service.options.Threads != nil {
		service.options.Threads.TurnStarted(ctx, record.ID)
	}
	service.PublishBotOfSession(ctx, record.ID)
}

func (service *Service) PreparePrompt(ctx context.Context, turn session.Turn, prompt harness.Prompt) harness.Prompt {
	botID := turn.Session.BotID
	if botID == "" {
		return prompt
	}
	record, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return prompt
	}
	job, _ := service.options.Store.CurrentJob(ctx, botID)
	input := promptInput{
		Name:        record.Name,
		Home:        service.workingHome(botID),
		JobVersion:  job.Version,
		Job:         job.Text,
		Now:         service.options.Now(),
		Trigger:     turn.Trigger,
		Handoff:     turn.Handoff,
		Routines:    service.routinesText(ctx, botID),
		Watchers:    service.watchersText(ctx, botID),
		Notes:       turn.Notes,
		Groups:      service.groupsLine(ctx, botID) + service.groupTasksText(ctx, botID),
		Tasks:       service.tasksText(ctx, botID),
		Connections: service.connectionsText(ctx, botID),
		Computer:    service.computerText(ctx, botID),
		OnPC:        service.options.Computers != nil && service.options.Computers.OnPC(ctx, botID),
	}
	if turn.Session.ID == record.SessionID {
		input.Notes = append(input.Notes, service.options.Inbox.TakeNotes(botID)...)
	}
	input.Offline, input.NoComputer = service.computerProblem(ctx, botID)
	input.BackOnline = service.cameBackOnline(botID, input.Offline != "" || input.NoComputer)
	if !input.NoComputer {
		input.Storage, input.StorageWarning = service.storageText(ctx, record)
	}
	if turn.Fresh || !service.knowsJob(botID) {
		service.addSelfKnowledge(ctx, botID, &input)
	}
	if turn.Origin.IsGroup() {
		prompt.Text = service.groupContext(ctx, botID) + prompt.Text
	}
	if thread, found := service.threadOfSession(ctx, turn.Session.ID); found {
		prompt.Text = service.options.Threads.PromptBlock(ctx, thread, turn.Fresh) + prompt.Text
	}
	service.mutex.Lock()
	lastInjected, known := service.injected[botID]
	service.injected[botID] = job.Version
	service.mutex.Unlock()
	if turn.Fresh || !known {
		prompt.Text = sessionBlock(input) + prompt.Text
		return prompt
	}
	prompt.Text = turnBlock(input, job.Version != lastInjected) + prompt.Text
	return prompt
}

func (service *Service) AfterTurn(ctx context.Context, record store.Session) {
	if record.BotID == "" {
		return
	}
	if service.options.Threads != nil {
		service.options.Threads.TurnEnded(ctx, record.ID)
	}
	service.PublishBotOfSession(ctx, record.ID)
	go service.recordHistory(context.WithoutCancel(ctx), record.BotID)
}

func (service *Service) groupsLine(ctx context.Context, botID string) string {
	if service.options.Groups == nil {
		return ""
	}
	return service.options.Groups.GroupsLine(ctx, botID)
}

func (service *Service) groupContext(ctx context.Context, botID string) string {
	if service.options.Groups == nil {
		return ""
	}
	return service.options.Groups.Context(ctx, botID)
}

func (service *Service) knowsJob(botID string) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	_, known := service.injected[botID]
	return known
}

func (service *Service) addSelfKnowledge(ctx context.Context, botID string, input *promptInput) {
	input.Soul = service.soulSection(ctx, botID)
	input.User = bookSection(userBook, service.readBook(ctx, botID, userBook), "who the user is and how they want you to work")
	input.Memory = bookSection(notesBook, service.readBook(ctx, botID, notesBook), "facts true in every conversation")
	input.Skills = service.skillsSection(ctx, botID, input.Offline != "", input.NoComputer)
	input.Teammates = service.teammatesSection(ctx, botID)
}

func (service *Service) computerProblem(ctx context.Context, botID string) (string, bool) {
	if service.options.Reach == nil {
		return "", false
	}
	err := service.options.Reach(ctx, botID)
	if errors.Is(err, computer.ErrNoComputer) {
		return "", true
	}
	if !computer.IsOffline(err) {
		return "", false
	}
	if message, known := problem.Message(err); known {
		return message, false
	}
	return err.Error(), false
}

func (service *Service) skillsSection(ctx context.Context, botID string, offline bool, noComputer bool) string {
	if noComputer {
		return builtinSkillsIndex() + "\nYour skills: none yet; they live on your computer, and you have none.\n"
	}
	if offline {
		return builtinSkillsIndex() + "\nYour skills: unavailable this turn, because your computer is offline.\n"
	}
	return builtinSkillsIndex() + skillsIndex(service.skills(ctx, botID))
}

func (service *Service) ShowPath(ctx context.Context, sessionID string, path string) string {
	if service.options.Computers == nil {
		return path
	}
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil || record.BotID == "" {
		return path
	}
	if shown, onPC := service.options.Computers.PathOnPC(ctx, record.BotID, path); onPC {
		return shown
	}
	return path
}
