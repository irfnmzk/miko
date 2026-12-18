package pcbrowser

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/cdp"
)

type fakeChrome struct {
	mutex    sync.Mutex
	received []string
}

func (chrome *fakeChrome) saw(entry string) {
	chrome.mutex.Lock()
	defer chrome.mutex.Unlock()
	chrome.received = append(chrome.received, entry)
}

func (chrome *fakeChrome) hasSeen(entry string) bool {
	chrome.mutex.Lock()
	defer chrome.mutex.Unlock()
	for _, each := range chrome.received {
		if each == entry {
			return true
		}
	}
	return false
}

func (chrome *fakeChrome) serve(t *testing.T) string {
	routes := http.NewServeMux()
	var address string
	routes.HandleFunc("/json/version", func(writer http.ResponseWriter, _ *http.Request) {
		writer.Write([]byte(`{"webSocketDebuggerUrl":"ws://` + address + `/devtools/browser/1"}`))
	})
	routes.HandleFunc("/devtools/browser/1", func(writer http.ResponseWriter, request *http.Request) {
		socket, err := websocket.Accept(writer, request, nil)
		if err != nil {
			return
		}
		chrome.answer(request.Context(), socket)
	})
	server := httptest.NewServer(routes)
	t.Cleanup(server.Close)
	address = strings.TrimPrefix(server.URL, "http://")
	return address
}

func (chrome *fakeChrome) answer(ctx context.Context, socket *websocket.Conn) {
	for {
		_, data, err := socket.Read(ctx)
		if err != nil {
			return
		}
		var call struct {
			ID        int64  `json:"id"`
			Method    string `json:"method"`
			SessionID string `json:"sessionId"`
		}
		json.Unmarshal(data, &call)
		chrome.saw(call.Method + "@" + call.SessionID)
		result := `{}`
		switch call.Method {
		case "Target.getTargets":
			result = `{"targetInfos":[{"targetId":"t1","type":"page","title":"Example","url":"https://example.com"}]}`
		case "Target.attachToTarget":
			result = `{"sessionId":"s1"}`
		}
		socket.Write(ctx, websocket.MessageText, []byte(`{"id":`+jsonNumber(call.ID)+`,"result":`+result+`}`))
		if call.Method == "Page.startScreencast" {
			socket.Write(ctx, websocket.MessageText, []byte(`{"method":"Page.screencastFrame","sessionId":"s1","params":{"data":"ZnJhbWU=","sessionId":7,"metadata":{"deviceWidth":1280,"deviceHeight":800}}}`))
		}
	}
}

func jsonNumber(value int64) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

func TestTheViewerSeesTheActiveTabAndCanClickIntoIt(t *testing.T) {
	chrome := &fakeChrome{}
	address := chrome.serve(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dial := func(ctx context.Context, network string, address string) (net.Conn, error) {
		var dialer net.Dialer
		return dialer.DialContext(ctx, network, address)
	}
	browser, err := cdp.Connect(ctx, dial, address)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer browser.Close()
	views := make(chan api.BrowserView, 32)
	inputs := make(chan api.BrowserInput, 1)
	go Serve(ctx, browser, false, func(view api.BrowserView) { views <- view }, inputs)

	frame, tabs := waitForViews(t, views)
	inputs <- api.BrowserInput{Type: api.BrowserInputMouse, Event: "mousePressed", X: 10, Y: 20, Button: "left", ClickCount: 1}

	if frame.Frame != "ZnJhbWU=" || frame.Width != 1280 || frame.Height != 800 {
		t.Fatalf("frame = %+v", frame)
	}
	if len(tabs.Tabs) != 1 || !tabs.Tabs[0].Active || tabs.Tabs[0].Title != "Example" {
		t.Fatalf("tabs = %+v", tabs)
	}
	deadline := time.Now().Add(2 * time.Second)
	for !chrome.hasSeen("Input.dispatchMouseEvent@s1") || !chrome.hasSeen("Page.screencastFrameAck@s1") {
		if time.Now().After(deadline) {
			t.Fatalf("chrome saw %v", chrome.received)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func waitForViews(t *testing.T, views <-chan api.BrowserView) (api.BrowserView, api.BrowserView) {
	t.Helper()
	var frame, tabs api.BrowserView
	timeout := time.After(2 * time.Second)
	for frame.Type == "" || tabs.Type == "" || len(tabs.Tabs) == 0 || !tabs.Tabs[0].Active {
		select {
		case view := <-views:
			if view.Type == api.BrowserViewFrame {
				frame = view
			}
			if view.Type == api.BrowserViewTabs {
				tabs = view
			}
		case <-timeout:
			t.Fatalf("no frame and tabs; frame %+v tabs %+v", frame, tabs)
		}
	}
	return frame, tabs
}
