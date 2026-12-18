package pcbrowser

import (
	"context"
	"encoding/json"
	"slices"
	"sync"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/cdp"
)

const (
	frameQuality = 60
	FrameWidth   = 1280
	FrameHeight  = 800
)

type tab struct {
	id    string
	title string
	url   string
}

type session struct {
	browser   *cdp.Conn
	send      func(api.BrowserView)
	visible   bool
	mutex     sync.Mutex
	tabs      []tab
	known     map[string]bool
	active    string
	attached  string
	following bool
}

type targetInfo struct {
	TargetID string `json:"targetId"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	URL      string `json:"url"`
}

func Serve(ctx context.Context, browser *cdp.Conn, visible bool, send func(api.BrowserView), inputs <-chan api.BrowserInput) error {
	viewing := &session{browser: browser, send: send, visible: visible, known: map[string]bool{}}
	if err := viewing.start(ctx); err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-browser.Done():
			send(api.BrowserView{Type: api.BrowserViewClosed})
			return nil
		case event := <-browser.Events():
			viewing.handle(ctx, event)
		case input, open := <-inputs:
			if !open {
				return nil
			}
			viewing.apply(ctx, input)
		}
	}
}

func (viewing *session) start(ctx context.Context) error {
	var listed struct {
		Targets []targetInfo `json:"targetInfos"`
	}
	if err := viewing.browser.Call(ctx, "", "Target.getTargets", nil, &listed); err != nil {
		return err
	}
	for _, info := range listed.Targets {
		viewing.remember(info)
	}
	viewing.following = true
	if err := viewing.browser.Call(ctx, "", "Target.setDiscoverTargets", map[string]any{"discover": true}, nil); err != nil {
		return err
	}
	if len(viewing.tabs) > 0 {
		viewing.activate(ctx, viewing.tabs[len(viewing.tabs)-1].id)
	}
	viewing.sendTabs()
	return nil
}

func (viewing *session) remember(info targetInfo) bool {
	if info.Type != "page" {
		return false
	}
	viewing.mutex.Lock()
	defer viewing.mutex.Unlock()
	fresh := !viewing.known[info.TargetID]
	viewing.known[info.TargetID] = true
	for index := range viewing.tabs {
		if viewing.tabs[index].id == info.TargetID {
			viewing.tabs[index].title, viewing.tabs[index].url = info.Title, info.URL
			return false
		}
	}
	viewing.tabs = append(viewing.tabs, tab{id: info.TargetID, title: info.Title, url: info.URL})
	return fresh
}

func (viewing *session) handle(ctx context.Context, event cdp.Event) {
	switch event.Method {
	case "Target.targetCreated", "Target.targetInfoChanged":
		var params struct {
			Info targetInfo `json:"targetInfo"`
		}
		if json.Unmarshal(event.Params, &params) != nil {
			return
		}
		if viewing.remember(params.Info) && event.Method == "Target.targetCreated" && viewing.following {
			viewing.activate(ctx, params.Info.TargetID)
		}
		viewing.sendTabs()
	case "Target.targetDestroyed":
		var params struct {
			TargetID string `json:"targetId"`
		}
		if json.Unmarshal(event.Params, &params) == nil {
			viewing.forget(ctx, params.TargetID)
		}
	case "Page.screencastFrame":
		viewing.relayFrame(ctx, event)
	}
}

func (viewing *session) forget(ctx context.Context, targetID string) {
	viewing.mutex.Lock()
	viewing.tabs = slices.DeleteFunc(viewing.tabs, func(each tab) bool { return each.id == targetID })
	wasActive := viewing.active == targetID
	if wasActive {
		viewing.active, viewing.attached = "", ""
	}
	last := ""
	if len(viewing.tabs) > 0 {
		last = viewing.tabs[len(viewing.tabs)-1].id
	}
	viewing.mutex.Unlock()
	if wasActive && last != "" {
		viewing.activate(ctx, last)
	}
	viewing.sendTabs()
}

func (viewing *session) activate(ctx context.Context, targetID string) {
	viewing.mutex.Lock()
	previous := viewing.attached
	viewing.mutex.Unlock()
	if previous != "" {
		viewing.browser.Call(ctx, previous, "Page.stopScreencast", nil, nil)
		viewing.browser.Call(ctx, "", "Target.detachFromTarget", map[string]any{"sessionId": previous}, nil)
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := viewing.browser.Call(ctx, "", "Target.attachToTarget", map[string]any{"targetId": targetID, "flatten": true}, &attached); err != nil {
		viewing.send(api.BrowserView{Type: api.BrowserViewError, Error: err.Error(), Visible: viewing.visible})
		return
	}
	viewing.mutex.Lock()
	viewing.active, viewing.attached = targetID, attached.SessionID
	viewing.mutex.Unlock()
	viewing.browser.Call(ctx, "", "Target.activateTarget", map[string]any{"targetId": targetID}, nil)
	viewing.browser.Call(ctx, attached.SessionID, "Page.enable", nil, nil)
	viewing.browser.Call(ctx, attached.SessionID, "Page.startScreencast", map[string]any{
		"format": "jpeg", "quality": frameQuality, "maxWidth": FrameWidth, "maxHeight": FrameHeight,
	}, nil)
	viewing.sendTabs()
}

func (viewing *session) relayFrame(ctx context.Context, event cdp.Event) {
	var frame struct {
		Data     string `json:"data"`
		Number   int    `json:"sessionId"`
		Metadata struct {
			Width  float64 `json:"deviceWidth"`
			Height float64 `json:"deviceHeight"`
		} `json:"metadata"`
	}
	if json.Unmarshal(event.Params, &frame) != nil {
		return
	}
	go viewing.browser.Call(ctx, event.SessionID, "Page.screencastFrameAck", map[string]any{"sessionId": frame.Number}, nil)
	viewing.mutex.Lock()
	current := event.SessionID == viewing.attached
	viewing.mutex.Unlock()
	if !current {
		return
	}
	viewing.send(api.BrowserView{Type: api.BrowserViewFrame, Frame: frame.Data, Width: int(frame.Metadata.Width), Height: int(frame.Metadata.Height), Visible: viewing.visible})
}

func (viewing *session) sendTabs() {
	viewing.mutex.Lock()
	tabs := make([]api.BrowserTab, 0, len(viewing.tabs))
	for _, each := range viewing.tabs {
		tabs = append(tabs, api.BrowserTab{ID: each.id, Title: each.title, URL: each.url, Active: each.id == viewing.active})
	}
	viewing.mutex.Unlock()
	viewing.send(api.BrowserView{Type: api.BrowserViewTabs, Tabs: tabs, Visible: viewing.visible})
}

func (viewing *session) activeSession() string {
	viewing.mutex.Lock()
	defer viewing.mutex.Unlock()
	return viewing.attached
}
