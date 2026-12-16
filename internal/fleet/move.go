package fleet

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/problem"
)

var errOldComputerUnreachable = errors.New("old computer unreachable")

type move struct {
	botID      string
	fromID     string
	computerID string
	force      bool
}

func (service *Service) Move(ctx context.Context, botID string, computerID string, force bool) error {
	if _, err := service.computerForBot(ctx, botID, computerID); err != nil {
		return err
	}
	job, done, err := service.beginMove(ctx, botID, computerID, force, false)
	if err != nil || done {
		return err
	}
	go service.runMove(job, func(string) {})
	return nil
}

func (service *Service) MoveAndWait(ctx context.Context, botID string, computerID string, progress computer.Progress) error {
	job, done, err := service.beginMove(ctx, botID, computerID, false, true)
	if err != nil || done {
		return err
	}
	return service.runMove(job, progress)
}

func (service *Service) beginMove(ctx context.Context, botID string, computerID string, force bool, fromTurn bool) (move, bool, error) {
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
	if !fromTurn && service.botBusy(ctx, botID) {
		return move{}, false, problem.New("The bot is working. Move it when it's done.")
	}
	if !service.startMove(botID, computerID) {
		return move{}, false, problem.New("The bot is already moving.")
	}
	service.botChanged(ctx, botID)
	return move{botID: botID, fromID: currentID, computerID: computerID, force: force}, false, nil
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
			CanForce:   errors.Is(err, errOldComputerUnreachable),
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
	if job.fromID == "" {
		return nil
	}
	source, err := service.computer(ctx, job.fromID)
	if errors.Is(err, errLocalOff) {
		return nil
	}
	if err != nil {
		return err
	}
	service.setMoveStep(ctx, job.botID, api.MoveCopying)
	progress("Copying the bot's home…")
	return service.copyHome(ctx, job.botID, source, destination, job.force)
}

func (service *Service) setMoveStep(ctx context.Context, botID string, step api.MoveStep) {
	service.mutex.Lock()
	state := service.moves[botID]
	state.Step = step
	service.moves[botID] = state
	service.mutex.Unlock()
	service.botChanged(ctx, botID)
}

func (service *Service) copyHome(ctx context.Context, botID string, source *computer.Computer, destination *computer.Computer, force bool) error {
	if err := source.Ensure(ctx); err != nil {
		if force {
			return nil
		}
		message := fmt.Sprintf("The bot's current computer can't be reached (%s). Move anyway to start with an empty home folder; its soul, memory and job come along.", describe(err))
		return fmt.Errorf("%w: %w", errOldComputerUnreachable, problem.New(message))
	}
	reader, writer := io.Pipe()
	exported := make(chan error, 1)
	go func() {
		err := source.ExportBotHome(ctx, botID, writer)
		writer.CloseWithError(err)
		exported <- err
	}()
	importErr := destination.ImportBotHome(ctx, botID, reader)
	reader.CloseWithError(importErr)
	if err := <-exported; err != nil {
		return fmt.Errorf("move the bot's home: %w", err)
	}
	if importErr != nil {
		return fmt.Errorf("move the bot's home: %w", importErr)
	}
	return nil
}

func (service *Service) botBusy(ctx context.Context, botID string) bool {
	service.mutex.Lock()
	busy := service.hooks.botBusy
	service.mutex.Unlock()
	return busy != nil && busy(ctx, botID)
}

func (service *Service) botChanged(ctx context.Context, botID string) {
	service.mutex.Lock()
	changed := service.hooks.botChanged
	service.mutex.Unlock()
	if changed != nil {
		changed(ctx, botID)
	}
}
