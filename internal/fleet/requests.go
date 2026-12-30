package fleet

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

type ComputerRequestInput struct {
	BotID         string
	BotSessionID  string
	ChatSessionID string
	Action        string
	Name          string
	Machine       string
	CPUs          float64
	MemoryGB      float64
}

func (service *Service) Request(ctx context.Context, input ComputerRequestInput) (string, error) {
	request, summary, err := service.checkRequest(ctx, input)
	if err != nil {
		return "", err
	}
	service.replaceOpenRequests(ctx, input.BotID)
	now := service.options.Now()
	request.ID, request.BotID, request.State, request.CreatedAt, request.UpdatedAt = newID(), input.BotID, store.ComputerRequestPending, now, now
	card := api.ComputerCard{RequestID: request.ID, BotID: input.BotID, Action: api.ComputerCardAction(request.Action), Computer: request.Name}
	item, err := service.sessions.AddComputerCard(ctx, session.ComputerCardRequest{
		ChatSessionID: input.ChatSessionID, BotSessionID: input.BotSessionID, Text: CardText(request.Action, request.Name), Card: card,
	})
	if err != nil {
		return "", err
	}
	request.ItemID = item.ID
	if err := service.options.Store.CreateComputerRequest(ctx, request); err != nil {
		return "", err
	}
	service.botChanged(ctx, input.BotID)
	return fmt.Sprintf("The user sees a card that only says: %s The details are not on it, so your message must say them: %s. If your message did not, write one short line with them now. Then end your turn; you get a new message when they answer.", CardText(request.Action, request.Name), summary), nil
}

func CardText(action string, name string) string {
	switch api.ComputerCardAction(action) {
	case api.ComputerCardCreate:
		return fmt.Sprintf("Create new computer %s?", name)
	case api.ComputerCardJoin:
		return fmt.Sprintf("Use computer %s?", name)
	case api.ComputerCardResize:
		return fmt.Sprintf("Resize computer %s?", name)
	case api.ComputerCardMove:
		return fmt.Sprintf("Move to computer %s?", name)
	}
	return fmt.Sprintf("Release computer %s?", name)
}

func (service *Service) checkRequest(ctx context.Context, input ComputerRequestInput) (store.ComputerRequest, string, error) {
	current, err := service.currentComputer(ctx, input.BotID)
	if err != nil {
		return store.ComputerRequest{}, "", err
	}
	switch api.ComputerCardAction(input.Action) {
	case api.ComputerCardCreate:
		return service.checkCreate(ctx, input)
	case api.ComputerCardJoin, api.ComputerCardMove:
		return service.checkSwitch(ctx, input, current)
	case api.ComputerCardResize:
		return service.checkResize(ctx, input, current)
	case api.ComputerCardRelease:
		if current == nil {
			return store.ComputerRequest{}, "", errors.New("you have no computer to release")
		}
		return store.ComputerRequest{Action: input.Action, Name: current.Name, ComputerID: current.ID}, "your home folder on it is kept, but the computer stops", nil
	}
	return store.ComputerRequest{}, "", errors.New("action must be create, join, resize, move or release")
}

func (service *Service) currentComputer(ctx context.Context, botID string) (*store.Computer, error) {
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil || computerID == "" {
		return nil, err
	}
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (service *Service) checkCreate(ctx context.Context, input ComputerRequestInput) (store.ComputerRequest, string, error) {
	ownerID, err := service.computerCreationOwner(ctx, input.BotID)
	if err != nil {
		return store.ComputerRequest{}, "", err
	}
	machine, err := service.machineNamed(ctx, input.Machine)
	if err != nil {
		return store.ComputerRequest{}, "", err
	}
	request := NewComputer{OwnerID: ownerID, Name: strings.TrimSpace(input.Name), MachineID: machine.ID, CPUs: orDefault(input.CPUs, DefaultCPUs), MemoryMB: memoryOf(input.MemoryGB)}.sized()
	if _, err := service.CheckNewComputer(ctx, request); err != nil {
		return store.ComputerRequest{}, "", errors.New(describe(err))
	}
	summary := fmt.Sprintf("on %s · %s", machine.Name, LimitsText(request.CPUs, request.MemoryMB))
	return store.ComputerRequest{Action: input.Action, Name: request.Name, MachineID: machine.ID, CPUs: request.CPUs, MemoryMB: request.MemoryMB}, summary, nil
}

func (service *Service) machineNamed(ctx context.Context, name string) (store.Machine, error) {
	machines, err := service.Machines(ctx)
	if err != nil {
		return store.Machine{}, err
	}
	if len(machines) == 0 {
		return store.Machine{}, errors.New("no machine is registered, so no computer can be made. Tell the user to add a machine in Settings → Computers")
	}
	names := []string{}
	for _, machine := range machines {
		if strings.EqualFold(machine.Name, strings.TrimSpace(name)) {
			return service.options.Store.Machine(ctx, machine.ID)
		}
		names = append(names, machine.Name)
	}
	return store.Machine{}, fmt.Errorf("machine must be one of: %s", strings.Join(names, ", "))
}

func (service *Service) checkSwitch(ctx context.Context, input ComputerRequestInput, current *store.Computer) (store.ComputerRequest, string, error) {
	target, err := service.options.Store.ComputerByName(ctx, strings.TrimSpace(input.Name))
	if errors.Is(err, store.ErrNotFound) {
		return store.ComputerRequest{}, "", errors.New("no computer has that name; see list_computers")
	}
	if err != nil {
		return store.ComputerRequest{}, "", err
	}
	if _, err := service.computerForBot(ctx, input.BotID, target.ID); err != nil {
		return store.ComputerRequest{}, "", errors.New("that computer belongs to someone else; use one of your owner's computers from list_computers, or ask to create one")
	}
	if current != nil && current.ID == target.ID {
		return store.ComputerRequest{}, "", fmt.Errorf("you are already on %s", target.Name)
	}
	action := string(api.ComputerCardJoin)
	if current != nil {
		action = string(api.ComputerCardMove)
	}
	summary, err := service.Describe(ctx, target.ID)
	if err != nil {
		return store.ComputerRequest{}, "", err
	}
	if current != nil {
		summary += ", and your home folder is copied there"
	}
	return store.ComputerRequest{Action: action, Name: target.Name, ComputerID: target.ID}, summary, nil
}

func (service *Service) checkResize(ctx context.Context, input ComputerRequestInput, current *store.Computer) (store.ComputerRequest, string, error) {
	if current == nil {
		return store.ComputerRequest{}, "", errors.New("you have no computer to resize; ask to create one")
	}
	if current.Standalone() {
		return store.ComputerRequest{}, "", errors.New("your computer is standalone; its limits are set where it runs")
	}
	if current.PC() {
		return store.ComputerRequest{}, "", errors.New("your computer is a pc; it has no limits to resize")
	}
	if onCloud(*current) {
		return store.ComputerRequest{}, "", errors.New(describe(errCloudFixedSize))
	}
	cpus := orDefault(input.CPUs, current.CPUs)
	memory := current.MemoryMB
	if input.MemoryGB > 0 {
		memory = memoryOf(input.MemoryGB)
	}
	if err := checkLimits(cpus, memory); err != nil {
		return store.ComputerRequest{}, "", errors.New(describe(err))
	}
	if err := service.checkQuota(ctx, quotaChange{ownerID: current.OwnerID, exceptID: current.ID, cpus: cpus, memoryMB: memory, addsComputer: true}); err != nil {
		return store.ComputerRequest{}, "", errors.New(describe(err))
	}
	if err := service.checkMachineRoom(ctx, *current, cpus, memory); err != nil {
		return store.ComputerRequest{}, "", errors.New(describe(err))
	}
	summary := fmt.Sprintf("from %s to %s", LimitsText(current.CPUs, current.MemoryMB), LimitsText(cpus, memory))
	return store.ComputerRequest{Action: input.Action, Name: current.Name, ComputerID: current.ID, CPUs: cpus, MemoryMB: memory}, summary, nil
}

func orDefault(value float64, fallback float64) float64 {
	if value > 0 {
		return value
	}
	return fallback
}

func memoryOf(gigabytes float64) int {
	if gigabytes <= 0 {
		return DefaultMemoryMB
	}
	return int(math.Round(gigabytes * 1024))
}

func (service *Service) replaceOpenRequests(ctx context.Context, botID string) {
	open, err := service.options.Store.OpenComputerRequests(ctx, botID)
	if err != nil {
		return
	}
	for _, request := range open {
		if request.State != store.ComputerRequestPending {
			continue
		}
		request.State = store.ComputerRequestReplaced
		request.UpdatedAt = service.options.Now()
		service.options.Store.UpdateComputerRequest(ctx, request)
		service.sessions.UpdateComputerCard(ctx, request.ItemID, api.ComputerCardReplaced, "", "")
	}
}

func (service *Service) Approve(ctx context.Context, requestID string) error {
	request, err := service.pendingRequest(ctx, requestID)
	if err != nil {
		return err
	}
	if err := service.requireCardActor(ctx, request.ItemID); err != nil {
		return err
	}
	if api.ComputerCardAction(request.Action) == api.ComputerCardCreate {
		if _, err := service.computerCreationOwner(ctx, request.BotID); err != nil {
			return err
		}
	}
	if service.hasWorkingRequest(ctx, request.BotID) {
		return problem.New("Another computer change for this bot is still running.")
	}
	request.State = store.ComputerRequestWorking
	request.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateComputerRequest(ctx, request); err != nil {
		return err
	}
	service.sessions.UpdateComputerCard(ctx, request.ItemID, api.ComputerCardWorking, "Working…", "")
	go service.carryOutRequest(request)
	return nil
}

func (service *Service) hasWorkingRequest(ctx context.Context, botID string) bool {
	open, err := service.options.Store.OpenComputerRequests(ctx, botID)
	if err != nil {
		return false
	}
	for _, request := range open {
		if request.State == store.ComputerRequestWorking {
			return true
		}
	}
	return false
}

func (service *Service) Reject(ctx context.Context, requestID string) error {
	request, err := service.pendingRequest(ctx, requestID)
	if err != nil {
		return err
	}
	if err := service.requireCardActor(ctx, request.ItemID); err != nil {
		return err
	}
	note := fmt.Sprintf("The user rejected: %s\nDo not ask again the same way. Ask them in the chat what they want instead.", CardText(request.Action, request.Name))
	return service.finishRequest(ctx, request, store.ComputerRequestRejected, "", note)
}

func (service *Service) RejectCard(ctx context.Context, itemID string) error {
	request, err := service.options.Store.ComputerRequestOfItem(ctx, itemID)
	if err != nil {
		return err
	}
	return service.Reject(ctx, request.ID)
}

func (service *Service) requireCardActor(ctx context.Context, itemID string) error {
	item, err := service.options.Store.Item(ctx, itemID)
	if err != nil {
		return err
	}
	return service.sessions.RequireCardActor(ctx, item)
}

func (service *Service) pendingRequest(ctx context.Context, requestID string) (store.ComputerRequest, error) {
	request, err := service.options.Store.ComputerRequest(ctx, requestID)
	if err != nil {
		return store.ComputerRequest{}, err
	}
	if request.State != store.ComputerRequestPending {
		return store.ComputerRequest{}, problem.New("This card is already answered.")
	}
	return request, nil
}

func (service *Service) carryOutRequest(request store.ComputerRequest) {
	ctx := service.watching
	progress := func(step string) {
		service.sessions.UpdateComputerCard(ctx, request.ItemID, api.ComputerCardWorking, step, "")
	}
	result, err := service.perform(ctx, request, progress)
	if err != nil {
		note := fmt.Sprintf("The user approved: %s\nBut it failed: %s\nTell the user in one line, and suggest what to try.", CardText(request.Action, request.Name), describe(err))
		service.finishRequest(ctx, request, store.ComputerRequestFailed, describe(err), note)
		return
	}
	note := fmt.Sprintf("The user approved: %s\nDone: %s. Continue the work that needed it.", CardText(request.Action, request.Name), result)
	service.finishRequest(ctx, request, store.ComputerRequestDone, "", note)
}

func (service *Service) perform(ctx context.Context, request store.ComputerRequest, progress func(step string)) (string, error) {
	switch api.ComputerCardAction(request.Action) {
	case api.ComputerCardCreate:
		ownerID, err := service.computerCreationOwner(ctx, request.BotID)
		if err != nil {
			return "", err
		}
		created, err := service.CreateComputer(ctx, NewComputer{OwnerID: ownerID, Name: request.Name, MachineID: request.MachineID, CPUs: request.CPUs, MemoryMB: request.MemoryMB}, progress)
		if err != nil {
			return "", err
		}
		if err := service.MoveAndWait(ctx, request.BotID, created.ID, progress); err != nil {
			return "", err
		}
		return service.yourComputer(ctx, created.ID)
	case api.ComputerCardJoin, api.ComputerCardMove:
		if err := service.Assign(ctx, request.BotID, request.ComputerID, progress); err != nil {
			return "", err
		}
		return service.yourComputer(ctx, request.ComputerID)
	case api.ComputerCardResize:
		if _, err := service.Resize(ctx, request.ComputerID, request.CPUs, request.MemoryMB); err != nil {
			return "", err
		}
		return service.yourComputer(ctx, request.ComputerID)
	}
	if err := service.Release(ctx, request.BotID); err != nil {
		return "", err
	}
	return "you have no computer now", nil
}

func (service *Service) yourComputer(ctx context.Context, computerID string) (string, error) {
	described, err := service.Describe(ctx, computerID)
	if err != nil {
		return "", err
	}
	return "your computer is " + described, nil
}

func (service *Service) finishRequest(ctx context.Context, request store.ComputerRequest, state store.ComputerRequestState, failure string, note string) error {
	request.State = state
	request.Error = failure
	request.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateComputerRequest(ctx, request); err != nil {
		return err
	}
	_, err := service.sessions.SettleComputerCard(ctx, request.ItemID, api.ComputerCardState(state), failure, note)
	service.botChanged(ctx, request.BotID)
	return err
}

func (service *Service) RecoverRequests(ctx context.Context) {
	failed, err := service.options.Store.FailWorkingComputerRequests(ctx, "miko restarted before this finished", service.options.Now())
	if err != nil {
		return
	}
	for _, request := range failed {
		service.sessions.UpdateComputerCard(ctx, request.ItemID, api.ComputerCardFailed, "", request.Error)
	}
}
