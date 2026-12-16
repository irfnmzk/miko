package watcher

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const maxWatchersPerBot = 10

type Publisher interface {
	Publish(event api.Event)
}

type CallTool func(ctx context.Context, botID string, tool string, arguments json.RawMessage) (string, error)

type Options struct {
	Store     *store.Store
	Sessions  *session.Service
	Publisher Publisher
	Call      CallTool
	Location  *time.Location
	Now       func() time.Time
}

type Service struct {
	options Options
	mutex   sync.Mutex
	busy    map[string]bool
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.Location == nil {
		options.Location = time.Local
	}
	return &Service{options: options, busy: map[string]bool{}}
}

func (service *Service) Create(ctx context.Context, botID string, spec Spec) (store.Watcher, Preview, error) {
	checked, err := spec.check()
	if err != nil {
		return store.Watcher{}, Preview{}, err
	}
	if err := service.checkRoom(ctx, botID, checked.name); err != nil {
		return store.Watcher{}, Preview{}, err
	}
	now := service.options.Now()
	watcher := store.Watcher{ID: newID(), BotID: botID, CreatedAt: now, UpdatedAt: now, Seen: "[]"}
	checked.fill(&watcher)
	preview, err := service.baseline(ctx, &watcher)
	if err != nil {
		return store.Watcher{}, Preview{}, err
	}
	watcher.NextCheckAt = service.nextCheck(watcher, now)
	if err := service.options.Store.CreateWatcher(ctx, watcher); err != nil {
		return store.Watcher{}, Preview{}, err
	}
	service.publish(ctx, botID)
	return watcher, preview, nil
}

func (service *Service) checkRoom(ctx context.Context, botID string, name string) error {
	watchers, err := service.Watchers(ctx, botID)
	if err != nil {
		return err
	}
	if len(watchers) >= maxWatchersPerBot {
		return fmt.Errorf("you already have %d watchers, the most a bot can keep; delete one you no longer need", maxWatchersPerBot)
	}
	for _, watcher := range watchers {
		if strings.EqualFold(watcher.Name, name) {
			return fmt.Errorf("you already have a watcher named %q; update it or pick another name", name)
		}
	}
	return nil
}

func (service *Service) baseline(ctx context.Context, watcher *store.Watcher) (Preview, error) {
	result, err := service.options.Call(ctx, watcher.BotID, watcher.Tool, json.RawMessage(watcher.Arguments))
	if err != nil {
		return Preview{}, err
	}
	items, err := filterOf(*watcher).Extract(result)
	if err != nil {
		return Preview{}, err
	}
	watcher.Seen = EncodeSeen(Remember(nil, items))
	watcher.LastCheckedAt = service.options.Now()
	return previewOf(filterOf(*watcher), items), nil
}

func (service *Service) Update(ctx context.Context, botID string, reference string, change Change) (store.Watcher, *Preview, error) {
	current, err := service.require(ctx, botID, reference)
	if err != nil {
		return store.Watcher{}, nil, err
	}
	checked, err := change.applyTo(specOf(current)).check()
	if err != nil {
		return store.Watcher{}, nil, err
	}
	if !strings.EqualFold(checked.name, current.Name) {
		if err := service.checkName(ctx, botID, checked.name); err != nil {
			return store.Watcher{}, nil, err
		}
	}
	updated := current
	checked.fill(&updated)
	var preview *Preview
	if pollChanged(current, updated) {
		fresh, err := service.baseline(ctx, &updated)
		if err != nil {
			return store.Watcher{}, nil, err
		}
		preview = &fresh
	}
	service.applyPause(&updated, change.Paused)
	updated.NextCheckAt = service.nextCheck(updated, service.options.Now())
	updated.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateWatcher(ctx, updated); err != nil {
		return store.Watcher{}, nil, err
	}
	service.publish(ctx, botID)
	return updated, preview, nil
}

func (service *Service) checkName(ctx context.Context, botID string, name string) error {
	if _, found, _ := service.find(ctx, botID, name); found {
		return fmt.Errorf("you already have a watcher named %q; pick another name", name)
	}
	return nil
}

func (service *Service) applyPause(watcher *store.Watcher, paused *bool) {
	if paused == nil {
		return
	}
	watcher.Paused = *paused
	if !*paused {
		watcher.PausedReason = ""
		watcher.Failures = 0
		watcher.LastError = ""
	}
}

func (service *Service) Delete(ctx context.Context, botID string, reference string) error {
	watcher, err := service.require(ctx, botID, reference)
	if err != nil {
		return err
	}
	if err := service.options.Store.DeleteWatcher(ctx, watcher.ID); err != nil {
		return err
	}
	service.publish(ctx, botID)
	return nil
}

func (service *Service) SetPausedByID(ctx context.Context, id string, paused bool) error {
	watcher, err := service.options.Store.Watcher(ctx, id)
	if err != nil {
		return err
	}
	_, _, err = service.Update(ctx, watcher.BotID, watcher.ID, Change{Paused: &paused})
	return err
}

func (service *Service) DeleteByID(ctx context.Context, id string) error {
	watcher, err := service.options.Store.Watcher(ctx, id)
	if err != nil {
		return err
	}
	return service.Delete(ctx, watcher.BotID, watcher.ID)
}

func (service *Service) Watchers(ctx context.Context, botID string) ([]store.Watcher, error) {
	return service.options.Store.WatchersOfBot(ctx, botID)
}

func (service *Service) require(ctx context.Context, botID string, reference string) (store.Watcher, error) {
	watcher, found, err := service.find(ctx, botID, reference)
	if err != nil {
		return store.Watcher{}, err
	}
	if !found {
		return store.Watcher{}, fmt.Errorf("no watcher called %q; list_watchers shows your watchers", reference)
	}
	return watcher, nil
}

func (service *Service) find(ctx context.Context, botID string, reference string) (store.Watcher, bool, error) {
	watchers, err := service.Watchers(ctx, botID)
	if err != nil {
		return store.Watcher{}, false, err
	}
	reference = strings.TrimSpace(reference)
	for _, watcher := range watchers {
		if watcher.ID == reference || strings.EqualFold(watcher.Name, reference) {
			return watcher, true, nil
		}
	}
	return store.Watcher{}, false, nil
}

func (service *Service) nextCheck(watcher store.Watcher, after time.Time) time.Time {
	return DecodeWindow(watcher.Window).NextOpen(after.Add(watcher.Every), service.options.Location)
}

func (service *Service) publish(ctx context.Context, botID string) {
	listed, err := service.List(ctx, botID)
	if err != nil {
		return
	}
	service.options.Publisher.Publish(api.Event{Type: api.EventWatchersChanged, BotID: botID, Watchers: listed})
}

func newID() string {
	bytes := make([]byte, 12)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
