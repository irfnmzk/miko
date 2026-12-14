package routine

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	maxNameCharacters         = 80
	maxInstructionsCharacters = 4000
)

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store     *store.Store
	Sessions  *session.Service
	Publisher Publisher
	Location  *time.Location
	Now       func() time.Time
}

type Service struct {
	options Options
	mutex   sync.Mutex
	running map[string]bool
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.Location == nil {
		options.Location = time.Local
	}
	return &Service{options: options, running: map[string]bool{}}
}

type Change struct {
	Name         *string         `json:"name"`
	Instructions *string         `json:"instructions"`
	Schedule     json.RawMessage `json:"schedule"`
	Paused       *bool           `json:"paused"`
}

func (service *Service) Create(ctx context.Context, botID string, name string, instructions string, rawSchedule json.RawMessage) (store.Routine, error) {
	schedule, err := ParseSchedule(rawSchedule)
	if err != nil {
		return store.Routine{}, err
	}
	name, instructions, err = checkText(name, instructions)
	if err != nil {
		return store.Routine{}, err
	}
	if _, found, _ := service.find(ctx, botID, name); found {
		return store.Routine{}, fmt.Errorf("you already have a routine named %q; update it or pick another name", name)
	}
	now := service.options.Now()
	routine := store.Routine{ID: newID(), BotID: botID, Name: name, Instructions: instructions, Schedule: schedule.Encode(), CreatedAt: now, UpdatedAt: now}
	routine.NextRunAt = service.nextRun(schedule, now)
	if err := service.options.Store.CreateRoutine(ctx, routine); err != nil {
		return store.Routine{}, err
	}
	service.publish(ctx, botID)
	return routine, nil
}

func checkText(name string, instructions string) (string, string, error) {
	name = strings.TrimSpace(name)
	instructions = strings.TrimSpace(instructions)
	if name == "" || instructions == "" {
		return "", "", errors.New("a routine needs a name and instructions")
	}
	if len(name) > maxNameCharacters {
		return "", "", errors.New("the name is too long; keep it under 80 characters")
	}
	if len(instructions) > maxInstructionsCharacters {
		return "", "", errors.New("the instructions are too long; keep them under 4000 characters")
	}
	return name, instructions, nil
}

func (service *Service) Update(ctx context.Context, botID string, reference string, change Change) (store.Routine, error) {
	routine, err := service.require(ctx, botID, reference)
	if err != nil {
		return store.Routine{}, err
	}
	if err := service.applyChange(&routine, change); err != nil {
		return store.Routine{}, err
	}
	routine.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateRoutine(ctx, routine); err != nil {
		return store.Routine{}, err
	}
	service.publish(ctx, botID)
	return routine, nil
}

func (service *Service) applyChange(routine *store.Routine, change Change) error {
	name, instructions := routine.Name, routine.Instructions
	if change.Name != nil {
		name = *change.Name
	}
	if change.Instructions != nil {
		instructions = *change.Instructions
	}
	name, instructions, err := checkText(name, instructions)
	if err != nil {
		return err
	}
	routine.Name, routine.Instructions = name, instructions
	if len(change.Schedule) > 0 && string(change.Schedule) != "null" {
		schedule, err := ParseSchedule(change.Schedule)
		if err != nil {
			return err
		}
		routine.Schedule = schedule.Encode()
		routine.NextRunAt = service.nextRun(schedule, service.options.Now())
	}
	if change.Paused != nil {
		service.setPaused(routine, *change.Paused)
	}
	return nil
}

func (service *Service) setPaused(routine *store.Routine, paused bool) {
	wasPaused := routine.Paused
	routine.Paused = paused
	if wasPaused && !paused {
		routine.NextRunAt = service.nextRun(DecodeSchedule(routine.Schedule), service.options.Now())
	}
}

func (service *Service) Delete(ctx context.Context, botID string, reference string) error {
	routine, err := service.require(ctx, botID, reference)
	if err != nil {
		return err
	}
	if err := service.options.Store.DeleteRoutine(ctx, routine.ID); err != nil {
		return err
	}
	service.publish(ctx, botID)
	return nil
}

func (service *Service) SetPausedByID(ctx context.Context, id string, paused bool) error {
	routine, err := service.options.Store.Routine(ctx, id)
	if err != nil {
		return err
	}
	_, err = service.Update(ctx, routine.BotID, routine.ID, Change{Paused: &paused})
	return err
}

func (service *Service) DeleteByID(ctx context.Context, id string) error {
	routine, err := service.options.Store.Routine(ctx, id)
	if err != nil {
		return err
	}
	return service.Delete(ctx, routine.BotID, routine.ID)
}

func (service *Service) Routines(ctx context.Context, botID string) ([]store.Routine, error) {
	return service.options.Store.RoutinesOfBot(ctx, botID)
}

func (service *Service) List(ctx context.Context, botID string) ([]api.Routine, error) {
	routines, err := service.Routines(ctx, botID)
	if err != nil {
		return nil, err
	}
	listed := make([]api.Routine, 0, len(routines))
	for _, routine := range routines {
		listed = append(listed, service.ToAPI(routine))
	}
	return listed, nil
}

func (service *Service) ToAPI(routine store.Routine) api.Routine {
	converted := api.Routine{
		ID:           routine.ID,
		BotID:        routine.BotID,
		Name:         routine.Name,
		Instructions: routine.Instructions,
		Schedule:     service.Describe(routine),
		Paused:       routine.Paused,
	}
	if !routine.NextRunAt.IsZero() {
		converted.NextRunAt = routine.NextRunAt.UTC().Format(time.RFC3339Nano)
	}
	return converted
}

func (service *Service) Describe(routine store.Routine) string {
	return DecodeSchedule(routine.Schedule).Describe(service.options.Location)
}

func (service *Service) require(ctx context.Context, botID string, reference string) (store.Routine, error) {
	routine, found, err := service.find(ctx, botID, reference)
	if err != nil {
		return store.Routine{}, err
	}
	if !found {
		return store.Routine{}, fmt.Errorf("no routine called %q; list_routines shows your routines", reference)
	}
	return routine, nil
}

func (service *Service) find(ctx context.Context, botID string, reference string) (store.Routine, bool, error) {
	routines, err := service.Routines(ctx, botID)
	if err != nil {
		return store.Routine{}, false, err
	}
	reference = strings.TrimSpace(reference)
	for _, routine := range routines {
		if routine.ID == reference || strings.EqualFold(routine.Name, reference) {
			return routine, true, nil
		}
	}
	return store.Routine{}, false, nil
}

func (service *Service) nextRun(schedule Schedule, after time.Time) time.Time {
	next, found := schedule.Next(after, service.options.Location)
	if !found {
		return time.Time{}
	}
	return next
}

func (service *Service) publish(ctx context.Context, botID string) {
	listed, err := service.List(ctx, botID)
	if err != nil {
		return
	}
	service.options.Publisher.Publish(api.Event{Type: api.EventRoutinesChanged, BotID: botID, Routines: listed})
}

func newID() string {
	bytes := make([]byte, 12)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func (service *Service) RecentResults(ctx context.Context, routineID string, count int) []string {
	runs, err := service.options.Store.RecentRuns(ctx, routineID, count)
	if err != nil {
		return nil
	}
	results := make([]string, 0, len(runs))
	for _, run := range runs {
		results = append(results, service.RunSummary(run))
	}
	return results
}
