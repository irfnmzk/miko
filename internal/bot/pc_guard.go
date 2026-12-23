package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"
	"unicode/utf8"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/session"
)

const (
	pcCommandTool        = "pc_command"
	pcCommandTimeout     = 10 * time.Minute
	pcCardCommandLength  = 60
	pcOutputLimit        = 8000
	writtenApprovalLasts = 10 * time.Minute
)

type pcCommandCall struct {
	Line      string `json:"line"`
	Directory string `json:"directory"`
}

type pcGuard struct {
	service       *Service
	machine       harness.Machine
	botID         string
	chatSessionID string
}

func (service *Service) onPC(ctx context.Context, botID string) bool {
	if service.options.Computers == nil {
		return false
	}
	_, onPC := service.options.Computers.PCHome(ctx, botID)
	return onPC
}

func (service *Service) GuardPCCommands(ctx context.Context, agentSessionID string, machine harness.Machine) harness.Machine {
	if service.options.Computers == nil {
		return machine
	}
	record, err := service.options.Store.SessionByHarnessSessionID(ctx, agentSessionID)
	if err != nil || record.BotID == "" {
		return machine
	}
	if _, onPC := service.options.Computers.PCHome(ctx, record.BotID); !onPC {
		return machine
	}
	return pcGuard{service: service, machine: machine, botID: record.BotID, chatSessionID: record.ID}
}

func (guard pcGuard) ReadFile(ctx context.Context, path string) ([]byte, error) {
	return guard.machine.ReadFile(ctx, path)
}

func (guard pcGuard) WriteFile(ctx context.Context, path string, content io.Reader) error {
	return guard.machine.WriteFile(ctx, path, content)
}

func (guard pcGuard) Start(ctx context.Context, command harness.MachineCommand) (harness.MachineProcess, error) {
	reason, risky := riskyCommand(command.Line)
	if !risky || guard.userAllowedInWriting(ctx, command) {
		return guard.machine.Start(ctx, command)
	}
	ctx, hold := session.WithCardHold(ctx)
	if err := guard.holdForApproval(ctx, command, reason); err != nil {
		return nil, err
	}
	answer, answered := guard.awaitAnswer(ctx, hold, command.ApprovalWait)
	if !answered {
		return nil, problem.New(fmt.Sprintf("This command %s on the user's PC, so it needs their approval. %s If they allow it, miko runs it and sends you the result.", reason, cardEndTurn))
	}
	if answer.Allowed {
		return guard.machine.Start(ctx, command)
	}
	return nil, problem.New(answer.Note)
}

func (guard pcGuard) awaitAnswer(ctx context.Context, hold *session.CardHold, limit time.Duration) (session.CardAnswer, bool) {
	if limit <= 0 {
		return guard.service.options.Sessions.AwaitCard(ctx, hold, true)
	}
	limited, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	return guard.service.options.Sessions.AwaitCard(limited, hold, true)
}

func (guard pcGuard) userAllowedInWriting(ctx context.Context, command harness.MachineCommand) bool {
	call, err := heldCommand(command)
	if err != nil {
		return false
	}
	since := time.Now().Add(-writtenApprovalLasts)
	return guard.service.options.Sessions.AnsweredByWritingSince(ctx, guard.chatSessionID, call, since)
}

func heldCommand(command harness.MachineCommand) (session.HeldToolCall, error) {
	arguments, err := json.Marshal(pcCommandCall{Line: command.Line, Directory: command.Directory})
	if err != nil {
		return session.HeldToolCall{}, err
	}
	return session.HeldToolCall{Tool: pcCommandTool, Arguments: arguments}, nil
}

func (guard pcGuard) holdForApproval(ctx context.Context, command harness.MachineCommand, reason string) error {
	call, err := heldCommand(command)
	if err != nil {
		return err
	}
	call.Command = &api.CardCommand{Line: command.Line, Directory: command.Directory, Reason: reason}
	request := session.CardRequest{
		ChatSessionID: guard.chatSessionID,
		BotSessionID:  guard.chatSessionID,
		BotID:         guard.botID,
		Text:          "Run on your PC: " + shortCommand(command.Line),
		ToolCall:      &call,
	}
	if _, err := guard.service.options.Sessions.RequestApproval(ctx, request); err != nil {
		return fmt.Errorf("ask to run a command that %s: %w", reason, err)
	}
	if record, err := guard.service.options.Store.Bot(ctx, guard.botID); err == nil {
		guard.service.publish(ctx, record)
	}
	return nil
}

func shortCommand(line string) string {
	if utf8.RuneCountInString(line) <= pcCardCommandLength {
		return line
	}
	return string([]rune(line)[:pcCardCommandLength]) + "…"
}

func (service *Service) runApprovedPCCommand(ctx context.Context, botID string, arguments json.RawMessage) string {
	var call pcCommandCall
	if err := json.Unmarshal(arguments, &call); err != nil {
		return "It did not run: the held command was unreadable."
	}
	ctx, cancel := context.WithTimeout(ctx, pcCommandTimeout)
	defer cancel()
	process, err := service.options.Computers.ForBot(botID).Start(ctx, harness.MachineCommand{Line: call.Line, Directory: call.Directory})
	if err != nil {
		return "It did not run: " + err.Error()
	}
	select {
	case <-process.Done():
	case <-ctx.Done():
		process.Kill()
		return "It ran for 10 minutes without finishing, so miko stopped it."
	}
	return fmt.Sprintf("Exit code %d.\n%s", process.ExitCode(), lastOutput(process.Output()))
}

func lastOutput(output []byte) string {
	output = bytes.TrimSpace(output)
	if len(output) <= pcOutputLimit {
		return string(output)
	}
	return "…" + string(output[len(output)-pcOutputLimit:])
}
