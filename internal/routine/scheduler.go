package routine

import (
	"context"
	"time"

	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	tickInterval      = 20 * time.Second
	lateThreshold     = 2 * time.Minute
	interruptedResult = "miko stopped while this run was going"
)

var ErrAlreadyRunning = problem.New("This routine is already running.")

func (service *Service) Run(ctx context.Context) {
	service.options.Store.FailRunningRuns(ctx, interruptedResult, service.options.Now())
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()
	for {
		service.tick(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (service *Service) tick(ctx context.Context) {
	routines, err := service.options.Store.ActiveRoutines(ctx)
	if err != nil {
		return
	}
	now := service.options.Now()
	for _, routine := range routines {
		if routine.NextRunAt.After(now) {
			continue
		}
		service.startDue(ctx, routine, now)
	}
}

func (service *Service) startDue(ctx context.Context, routine store.Routine, now time.Time) {
	lateBy := now.Sub(routine.NextRunAt)
	if lateBy < lateThreshold {
		lateBy = 0
	}
	routine.NextRunAt = service.nextRun(DecodeSchedule(routine.Schedule), now)
	routine.UpdatedAt = now
	if err := service.options.Store.UpdateRoutine(ctx, routine); err != nil {
		return
	}
	service.launch(ctx, routine, lateBy)
}

func (service *Service) RunNow(ctx context.Context, id string) error {
	routine, err := service.options.Store.Routine(ctx, id)
	if err != nil {
		return err
	}
	if !service.launch(ctx, routine, 0) {
		return ErrAlreadyRunning
	}
	return nil
}

func (service *Service) launch(ctx context.Context, routine store.Routine, lateBy time.Duration) bool {
	if !service.claim(routine.ID) {
		return false
	}
	go func() {
		defer service.release(routine.ID)
		service.execute(context.WithoutCancel(ctx), routine, lateBy)
	}()
	return true
}

func (service *Service) claim(routineID string) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.running[routineID] {
		return false
	}
	service.running[routineID] = true
	return true
}

func (service *Service) release(routineID string) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	delete(service.running, routineID)
}

func (service *Service) IsRunning(routineID string) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return service.running[routineID]
}
