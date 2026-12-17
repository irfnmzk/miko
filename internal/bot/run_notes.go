package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	TriggerRunNote       = "a message from one of your routines or watchers"
	runNoteFormat        = "Message from your %s %q, which ran on its own:\n%s"
	runNoticeFormat      = "Your %s %s sent a message."
	maxRunNoteCharacters = 4000
	runNoteSent          = "Sent to your main chat. It reads it right away."
)

var (
	errNoMainChatHere = errors.New("message_main_chat works only in your threads and in runs of your routines and watchers")
	errRunNoteEmpty   = errors.New("write the message")
	errRunNoteLong    = errors.New("keep the message under 4000 characters; name file paths instead of pasting files")
)

type backgroundRun struct {
	kind         string
	name         string
	markReported func(context.Context) error
}

func (service *Service) messageMainChatFromRun(ctx context.Context, botID string, sessionID string, text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", errRunNoteEmpty
	}
	if len([]rune(text)) > maxRunNoteCharacters {
		return "", errRunNoteLong
	}
	run, found := service.runOfSession(ctx, sessionID)
	if !found {
		return "", errNoMainChatHere
	}
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "", err
	}
	run.markReported(ctx)
	service.options.Sessions.AddNotice(ctx, bot.SessionID, fmt.Sprintf(runNoticeFormat, run.kind, run.name))
	service.options.Sessions.ContinueLater(ctx, bot.SessionID, TriggerRunNote, fmt.Sprintf(runNoteFormat, run.kind, run.name, text))
	return runNoteSent, nil
}

func (service *Service) runOfSession(ctx context.Context, sessionID string) (backgroundRun, bool) {
	store := service.options.Store
	if run, err := store.RunOfSession(ctx, sessionID); err == nil {
		mark := func(ctx context.Context) error { return store.MarkRunReported(ctx, run.ID) }
		return backgroundRun{kind: "routine", name: run.RoutineName, markReported: mark}, true
	}
	if run, err := store.WatcherRunOfSession(ctx, sessionID); err == nil {
		mark := func(ctx context.Context) error { return store.MarkWatcherRunReported(ctx, run.ID) }
		return backgroundRun{kind: "watcher", name: run.WatcherName, markReported: mark}, true
	}
	return backgroundRun{}, false
}
