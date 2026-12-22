package machinetools

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/mcp"
)

const ServerName = "computer"

type ServedOptions struct {
	URL        string
	Machines   harness.MachineFinder
	Background harness.Backgrounder
	Foreground time.Duration
}

type Session struct {
	ID      string
	Cwd     string
	Steered func() <-chan struct{}
}

type Served struct {
	options   ServedOptions
	mutex     sync.Mutex
	byToken   map[string]Session
	bySession map[string]string
}

func NewServed(options ServedOptions) *Served {
	if options.Foreground == 0 {
		options.Foreground = harness.ForegroundLimit
	}
	return &Served{options: options, byToken: map[string]Session{}, bySession: map[string]string{}}
}

func (served *Served) ToolServer(session Session) harness.ToolServer {
	served.mutex.Lock()
	defer served.mutex.Unlock()
	token, found := served.bySession[session.ID]
	if !found {
		token = newToken()
		served.bySession[session.ID] = token
	}
	served.byToken[token] = session
	return harness.ToolServer{
		Name:    ServerName,
		URL:     served.options.URL,
		Headers: []harness.Header{{Name: "Authorization", Value: "Bearer " + token}},
	}
}

func (served *Served) Forget(sessionID string) {
	served.mutex.Lock()
	defer served.mutex.Unlock()
	token, found := served.bySession[sessionID]
	if !found {
		return
	}
	delete(served.bySession, sessionID)
	delete(served.byToken, token)
}

func (served *Served) Resolve(token string) (mcp.Toolbox, bool) {
	served.mutex.Lock()
	defer served.mutex.Unlock()
	session, found := served.byToken[token]
	if !found || token == "" {
		return nil, false
	}
	return servedToolbox{served: served, session: session}, true
}

type servedToolbox struct {
	served  *Served
	session Session
}

func (box servedToolbox) Tools() []mcp.Tool {
	tools := []mcp.Tool{}
	for _, tool := range All() {
		tools = append(tools, mcp.Tool{Name: tool.Name, Description: tool.Description, InputSchema: tool.Parameters})
	}
	return tools
}

func (box servedToolbox) Call(ctx context.Context, name string, arguments json.RawMessage) (mcp.Result, error) {
	tool, found := Find(name)
	if !found {
		return mcp.Result{}, mcp.ErrUnknownTool
	}
	machine, err := box.served.options.Machines(ctx, box.session.ID)
	if err != nil {
		return mcp.Result{}, err
	}
	outcome := tool.Run(ctx, box.place(ctx, machine), arguments)
	if outcome.Failed {
		return mcp.Result{}, errors.New(outcome.Text)
	}
	return resultOf(outcome), nil
}

func (box servedToolbox) place(ctx context.Context, machine harness.Machine) Place {
	place := Place{Machine: machine, Cwd: box.session.Cwd, Steered: box.session.Steered, Foreground: box.served.options.Foreground}
	if box.served.options.Background != nil {
		place.Background = func(line string, process harness.MachineProcess) (string, error) {
			return box.served.options.Background(ctx, box.session.ID, line, process)
		}
	}
	return place
}

func resultOf(outcome Outcome) mcp.Result {
	result := mcp.Result{Text: outcome.Text}
	if len(outcome.Images) > 0 {
		result.Image = outcome.Images[0].Data
		result.ImageType = outcome.Images[0].MimeType
	}
	return result
}

func newToken() string {
	random := make([]byte, 24)
	rand.Read(random)
	return hex.EncodeToString(random)
}
