package computer

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func fakeBrowserOnPort(t *testing.T, port int) <-chan string {
	t.Helper()
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Skipf("port %d is busy: %v", port, err)
	}
	calls := make(chan string, 8)
	routes := http.NewServeMux()
	routes.HandleFunc("/json/version", func(writer http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(writer, `{"webSocketDebuggerUrl":"ws://127.0.0.1:%d/devtools/browser/1"}`, port)
	})
	routes.HandleFunc("/devtools/browser/1", func(writer http.ResponseWriter, request *http.Request) {
		socket, err := websocket.Accept(writer, request, nil)
		if err != nil {
			return
		}
		for {
			_, data, err := socket.Read(request.Context())
			if err != nil {
				return
			}
			var call struct {
				ID     int64  `json:"id"`
				Method string `json:"method"`
			}
			json.Unmarshal(data, &call)
			calls <- call.Method
			socket.Write(request.Context(), websocket.MessageText, fmt.Appendf(nil, `{"id":%d,"result":{}}`, call.ID))
		}
	})
	server := &http.Server{Handler: routes}
	go server.Serve(listener)
	t.Cleanup(func() { server.Close() })
	return calls
}

func TestQuittingTheAppClosesEveryMikoBrowserOnThisPC(t *testing.T) {
	mikoFolder := filepath.Join(t.TempDir(), "miko")
	pc := New(Options{PC: true, PCRoot: filepath.Join(mikoFolder, PCDataFolderName, "local")})
	pc.pcHost.makeFolder(context.Background(), pc.options.PCRoot)
	calls := fakeBrowserOnPort(t, pcBrowserPort(pc.options.PCRoot))

	ClosePCBrowsers(context.Background(), mikoFolder)

	select {
	case method := <-calls:
		if method != "Browser.close" {
			t.Fatalf("method = %q", method)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the browser was not asked to close")
	}
}
