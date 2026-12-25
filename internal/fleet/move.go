package fleet

import (
	"context"
	"fmt"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/problem"
)

type move struct {
	botID      string
	fromID     string
	computerID string
}

func (service *Service) Move(ctx context.Context, botID string, computerID string) error {
	if _, err := service.computerForBot(ctx, botID, computerID); err != nil {
		return err
	}
	job, done, err := service.beginMove(ctx, botID, computerID, false)
	if err != nil || done {
		return err
	}
	go service.runMove(job, func(string) {})
	return nil
}

func (service *Service) MoveAndWait(ctx context.Context, botID string, computerID string, progress computer.Progress) error {
	job, done, err := service.beginMove(ctx, botID, computerID, true)
	if err != nil || done {
		return err
	}
	return service.runMove(job, progress)
}

func (service *Service) beginMove(ctx context.Context, botID string, computerID string, fromTurn bool) (move, bool, error) {
	currentID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil {
		return move{}, false, err
	}
	if currentID == computerID {
		service.DismissMove(ctx, botID)
		return move{}, true, nil
	}
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return move{}, false, err
	}
	if record.Released() {
		return move{}, false, problem.New("That computer was released. Ask for it again to bring it back.")
	}
	if record.PC() {
		shared, err := service.options.Store.BotHasShares(ctx, botID)
		if err != nil {
			return move{}, false, err
		}
		if shared {
			return move{}, false, problem.New("A shared bot cannot move to a PC. Remove sharing first, then try again.")
		}
	}
	if !fromTurn && service.botBusy(ctx, botID) {
		return move{}, false, problem.New("The bot is working. Move it when it's done.")
	}
	if !service.startMove(botID, computerID) {
		return move{}, false, problem.New("The bot is already moving.")
	}
	service.botChanged(ctx, botID)
	return move{botID: botID, fromID: currentID, computerID: computerID}, false, nil
}

func (service *Service) MoveState(botID string) *api.BotMove {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	state, moving := service.moves[botID]
	if !moving {
		return nil
	}
	copied := state
	return &copied
}

func (service *Service) DismissMove(ctx context.Context, botID string) {
	service.mutex.Lock()
	state, moving := service.moves[botID]
	failed := moving && state.Step == api.MoveFailed
	if failed {
		delete(service.moves, botID)
	}
	service.mutex.Unlock()
	if failed {
		service.botChanged(ctx, botID)
	}
}

func (service *Service) RefuseWhileMoving(ctx context.Context, sessionID string) error {
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil || record.BotID == "" || !service.isMoving(record.BotID) {
		return nil
	}
	return problem.New("This bot is moving to another computer. Send your message when the move is done.")
}

func (service *Service) isMoving(botID string) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	state, moving := service.moves[botID]
	return moving && state.Step != api.MoveFailed
}

func (service *Service) startMove(botID string, computerID string) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if state, moving := service.moves[botID]; moving && state.Step != api.MoveFailed {
		return false
	}
	service.moves[botID] = api.BotMove{ComputerID: computerID, Step: api.MovePreparing}
	return true
}

func (service *Service) runMove(job move, progress computer.Progress) error {
	ctx := service.watching
	err := service.carryOut(ctx, job, progress)
	service.mutex.Lock()
	if err == nil {
		delete(service.moves, job.botID)
	} else {
		service.moves[job.botID] = api.BotMove{
			ComputerID: job.computerID,
			Step:       api.MoveFailed,
			Error:      describe(err),
		}
	}
	service.mutex.Unlock()
	service.botChanged(ctx, job.botID)
	return err
}

func (service *Service) carryOut(ctx context.Context, job move, progress computer.Progress) error {
	destination, err := service.computer(ctx, job.computerID)
	if err != nil {
		return err
	}
	if err := destination.EnsureWithProgress(ctx, progress); err != nil {
		return problem.New(fmt.Sprintf("The new computer can't be reached: %s", describe(err)))
	}
	if err := service.bringHome(ctx, job, destination, progress); err != nil {
		return err
	}
	if err := service.options.Store.SetBotComputer(ctx, job.botID, job.computerID); err != nil {
		return err
	}
	if job.fromID != "" {
		service.retireIfEmpty(ctx, job.fromID)
	}
	service.publishChanged()
	return nil
}

func (service *Service) bringHome(ctx context.Context, job move, destination *computer.Computer, progress computer.Progress) error {
	defer service.listenToCopy(job.botID, progress)()
	if err := service.saveBeforeLeaving(ctx, job, progress); err != nil {
		return err
	}
	service.forgetRestored(job.botID)
	service.setMoveStep(ctx, job.botID, api.MoveCopying)
	progress("Restoring the bot's files…")
	return service.ensureRestored(ctx, job.botID, job.computerID, destination)
}

func (service *Service) saveBeforeLeaving(ctx context.Context, job move, progress computer.Progress) error {
	if job.fromID == "" {
		return nil
	}
	source, err := service.computer(ctx, job.fromID)
	if isMachineOff(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if source.Ensure(ctx) != nil {
		return nil
	}
	service.setMoveStep(ctx, job.botID, api.MoveCopying)
	progress("Saving the bot's files…")
	service.saveOn(ctx, job.botID, job.fromID, source)
	return nil
}

func (service *Service) setMoveStep(ctx context.Context, botID string, step api.MoveStep) {
	service.mutex.Lock()
	state := service.moves[botID]
	state.Step = step
	state.CopiedBytes, state.TotalBytes = 0, 0
	service.moves[botID] = state
	service.mutex.Unlock()
	service.botChanged(ctx, botID)
}

func (service *Service) botBusy(ctx context.Context, botID string) bool {
	service.mutex.Lock()
	busy := service.hooks.botBusy
	service.mutex.Unlock()
	return busy != nil && busy(ctx, botID)
}

func (service *Service) stopBot(ctx context.Context, botID string) error {
	service.mutex.Lock()
	stop := service.hooks.stopBot
	service.mutex.Unlock()
	if stop == nil {
		return nil
	}
	return stop(ctx, botID)
}

func (service *Service) botChanged(ctx context.Context, botID string) {
	service.mutex.Lock()
	changed := service.hooks.botChanged
	service.mutex.Unlock()
	if changed != nil {
		changed(ctx, botID)
	}
}
