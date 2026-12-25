package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/fleet"
	"github.com/irfnmzk/miko/internal/mcp"
)

var listComputersSchema = json.RawMessage(`{"type": "object", "properties": {}}`)

var requestComputerSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "action": {"type": "string", "enum": ["create", "join", "resize", "move", "release"], "description": "create a new computer for you; join an existing one (or move to it when you already have one); resize yours; release yours when its work is over."},
    "name": {"type": "string", "description": "For create: a new name in lowercase letters, digits and dashes, like builds. For join and move: the computer's name from list_computers."},
    "machine": {"type": "string", "description": "For create: the machine's name from list_computers. Pick the one with enough free resources."},
    "cpus": {"type": "number", "description": "For create and resize: CPUs, like 2."},
    "memory_gb": {"type": "number", "description": "For create and resize: memory in GB, like 4."}
  },
  "required": ["action"]
}`)

func computerTools() []mcp.Tool {
	return []mcp.Tool{
		{Name: "list_computers", Description: "List the machines that can run computers with their free CPUs and memory, every computer with the bots on it, and which one is yours.", InputSchema: listComputersSchema},
		{Name: "request_computer", Description: "Ask the user to create, join, resize, move or release your computer. The card only shows the action and the computer's name, so first write one short message with why, which machine and what size. It returns when it is done.", InputSchema: requestComputerSchema},
	}
}

func (box toolbox) callComputerTool(ctx context.Context, name string, arguments json.RawMessage) (string, error) {
	if box.service.options.Computers == nil {
		return "", errors.New("computers are not available")
	}
	if name == "list_computers" {
		return box.service.computersOverview(ctx, box.botID)
	}
	return box.requestComputer(ctx, arguments)
}

func (box toolbox) requestComputer(ctx context.Context, arguments json.RawMessage) (string, error) {
	var input struct {
		Action   string  `json:"action"`
		Name     string  `json:"name"`
		Machine  string  `json:"machine"`
		CPUs     float64 `json:"cpus"`
		MemoryGB float64 `json:"memory_gb"`
	}
	if err := json.Unmarshal(arguments, &input); err != nil {
		return "", errors.New("arguments must be an object with an action")
	}
	bot, err := box.service.options.Store.Bot(ctx, box.botID)
	if err != nil {
		return "", err
	}
	reply, err := box.service.options.Computers.Request(ctx, fleet.ComputerRequestInput{
		BotID: box.botID, BotSessionID: box.service.botSession(ctx, bot), ChatSessionID: box.service.cardChat(ctx, bot),
		Action: input.Action, Name: input.Name, Machine: input.Machine, CPUs: input.CPUs, MemoryGB: input.MemoryGB,
	})
	if err == nil {
		box.service.tellMainChatAboutCard(ctx, box.botID, "approve a computer request ("+input.Action+")")
	}
	return reply, err
}

func (service *Service) computersOverview(ctx context.Context, botID string) (string, error) {
	machines, err := service.options.Computers.Machines(ctx)
	if err != nil {
		return "", err
	}
	everyComputer, err := service.options.Computers.Computers(ctx)
	if err != nil {
		return "", err
	}
	self, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "", err
	}
	computers := []api.Computer{}
	for _, each := range everyComputer {
		if each.OwnerID == self.OwnerID {
			computers = append(computers, each)
		}
	}
	var builder strings.Builder
	builder.WriteString("Machines:\n")
	machineNames := map[string]string{}
	for _, machine := range machines {
		machineNames[machine.ID] = machine.Name
		builder.WriteString("- " + machineLine(machine) + "\n")
	}
	if len(machines) == 0 {
		builder.WriteString("- none: only a new container computer needs one, which the user adds in Settings → Computers\n")
	}
	builder.WriteString("\nComputers:\n")
	for _, each := range computers {
		builder.WriteString("- " + service.computerLine(ctx, each, machineNames, botID) + "\n")
	}
	if len(computers) == 0 {
		builder.WriteString("- none yet\n")
	}
	builder.WriteString("\nYour computer: " + service.computerText(ctx, botID) + "\n")
	return builder.String(), nil
}

func machineLine(machine api.Machine) string {
	if machine.Kind == api.MachineCloud {
		return machine.Name + ": each computer gets its own machine; cpus and memory can't be chosen"
	}
	if machine.CPUs <= 0 {
		return machine.Name + ": size not known yet"
	}
	room := fleet.LimitsText(machine.RoomCPUs, machine.RoomMemoryMB)
	return fmt.Sprintf("%s: %s, room for %s more (computers can use up to 80%%)", machine.Name, fleet.LimitsText(machine.CPUs, machine.MemoryMB), room)
}

func (service *Service) computerLine(ctx context.Context, each api.Computer, machineNames map[string]string, botID string) string {
	if each.PC {
		return fmt.Sprintf("%s (the user's own PC, %s) · bots: %s", each.Name, each.Status, service.botNames(ctx, each.BotIDs, botID))
	}
	place := "standalone, " + string(each.Status)
	if !each.Standalone {
		place = "on " + machineNames[each.MachineID]
	}
	line := fmt.Sprintf("%s (%s) · %s", each.Name, place, fleet.LimitsText(each.CPUs, each.MemoryMB))
	if each.Status == api.ComputerReleased {
		return line + " · released; join it to bring it back"
	}
	return line + " · bots: " + service.botNames(ctx, each.BotIDs, botID)
}

func (service *Service) botNames(ctx context.Context, botIDs []string, you string) string {
	names := []string{}
	for _, botID := range botIDs {
		if botID == you {
			names = append(names, "you")
			continue
		}
		if record, err := service.options.Store.Bot(ctx, botID); err == nil {
			names = append(names, record.Name)
		}
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

func (service *Service) computerText(ctx context.Context, botID string) string {
	if service.options.Computers == nil {
		return ""
	}
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil || computerID == "" {
		return "none yet"
	}
	described, err := service.options.Computers.Describe(ctx, computerID)
	if err != nil {
		return "none yet"
	}
	others, _ := service.options.Store.BotsOnComputer(ctx, computerID)
	shared := []string{}
	for _, other := range others {
		if other != botID {
			shared = append(shared, other)
		}
	}
	if len(shared) == 0 {
		return described
	}
	return described + " · shared with " + service.botNames(ctx, shared, botID)
}
