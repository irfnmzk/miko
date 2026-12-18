package thread

import (
	"context"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

type pageSource struct {
	sessionID string
	threadID  string
	task      store.BotTask
}

func (service *Service) Pages(ctx context.Context, botID string) ([]api.BotPage, error) {
	sources, err := service.pageSources(ctx, botID)
	if err != nil {
		return nil, err
	}
	byFile := map[string]api.BotPage{}
	for _, source := range sources {
		items, err := service.options.Sessions.Items(ctx, source.sessionID)
		if err != nil {
			return nil, err
		}
		for _, page := range pagesShownIn(items, source) {
			key := homePath(page.File, source.threadID)
			if earlier, found := byFile[key]; !found || shownBefore(earlier, page) {
				byFile[key] = page
			}
		}
	}
	return newestFirst(byFile), nil
}

func (service *Service) pageSources(ctx context.Context, botID string) ([]pageSource, error) {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return nil, err
	}
	sources := []pageSource{{sessionID: bot.SessionID}}
	threads, err := service.options.Store.ThreadsOfBot(ctx, botID)
	if err != nil {
		return nil, err
	}
	for _, thread := range threads {
		task, err := service.options.Store.BotTask(ctx, thread.TaskID)
		if err != nil {
			continue
		}
		sources = append(sources, pageSource{sessionID: thread.SessionID, threadID: thread.ID, task: task})
	}
	return sources, nil
}

func pagesShownIn(items []api.Item, source pageSource) []api.BotPage {
	pages := []api.BotPage{}
	for _, item := range items {
		if item.Kind != api.ItemMessage || item.Role != "assistant" {
			continue
		}
		for _, shown := range PagesIn(item.Text) {
			pages = append(pages, api.BotPage{
				File:      shown.File,
				Title:     shown.Title,
				SessionID: source.sessionID,
				TaskID:    source.task.ID,
				TaskTitle: source.task.Title,
				ShownAt:   item.UpdatedAt,
			})
		}
	}
	return pages
}

func homePath(file string, threadID string) string {
	cleaned := path.Clean(strings.TrimPrefix(file, "./"))
	if threadID == "" || strings.HasPrefix(cleaned, "threads/") {
		return cleaned
	}
	return "threads/" + threadID + "/" + cleaned
}

func newestFirst(byFile map[string]api.BotPage) []api.BotPage {
	pages := make([]api.BotPage, 0, len(byFile))
	for _, page := range byFile {
		pages = append(pages, page)
	}
	sort.Slice(pages, func(first, second int) bool { return shownBefore(pages[second], pages[first]) })
	return pages
}

func shownBefore(first api.BotPage, second api.BotPage) bool {
	firstAt, _ := time.Parse(time.RFC3339Nano, first.ShownAt)
	secondAt, _ := time.Parse(time.RFC3339Nano, second.ShownAt)
	return firstAt.Before(secondAt)
}
