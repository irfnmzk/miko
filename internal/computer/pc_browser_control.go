package computer

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/cdp"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/pcbrowser"
)

const (
	pcBrowserStartLimit = 90 * time.Second
	pcBrowserStopLimit  = 10 * time.Second
	pcBrowserVisible    = "visible"
	pcBrowserHidden     = "hidden"
)

var ErrPCBrowserClosed = errors.New("the browser isn't open on this pc")

func (computer *Computer) OpenPCBrowser(ctx context.Context) (*cdp.Conn, error) {
	if !computer.options.PC {
		return nil, ErrNotOnPC
	}
	if err := computer.ensurePC(ctx); err != nil {
		return nil, err
	}
	dial := func(ctx context.Context, network string, address string) (net.Conn, error) {
		return computer.runner.dial(ctx, address)
	}
	browser, err := cdp.Connect(ctx, dial, computer.pcBrowserAddress())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPCBrowserClosed, err)
	}
	return browser, nil
}

func (computer *Computer) pcBrowserAddress() string {
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(pcBrowserPort(computer.options.PCRoot)))
}

func (computer *Computer) PCBrowserShown(ctx context.Context) bool {
	if computer.ensurePC(ctx) != nil {
		return false
	}
	content, err := computer.pcHost.readFile(ctx, computer.pcBrowserModeFile())
	return err == nil && strings.TrimSpace(string(content)) == pcBrowserVisible
}

func (computer *Computer) StartPCBrowser(ctx context.Context, botID string) error {
	home, err := computer.BotHomeOnPC(ctx, botID)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, pcBrowserStartLimit)
	defer cancel()
	run, err := computer.startOnPC(ctx, harness.MachineCommand{Line: "browser --miko-start", Directory: home, Environment: []string{"MIKO_BOT_ID=" + botID}})
	if err != nil {
		return err
	}
	select {
	case <-run.Done():
	case <-ctx.Done():
		run.Kill()
		return errors.New("the browser took too long to start")
	}
	if run.ExitCode() != 0 {
		return fmt.Errorf("start the browser: %s", strings.TrimSpace(string(run.Output())))
	}
	return nil
}

func (computer *Computer) ShowPCBrowser(ctx context.Context, botID string, shown bool) error {
	mode := pcBrowserHidden
	if shown {
		mode = pcBrowserVisible
	}
	if err := computer.ensurePC(ctx); err != nil {
		return err
	}
	if err := computer.pcHost.writeFile(ctx, computer.pcBrowserModeFile(), strings.NewReader(mode)); err != nil {
		return fmt.Errorf("save the browser mode: %w", err)
	}
	computer.closePCBrowser(ctx)
	return computer.StartPCBrowser(ctx, botID)
}

func (computer *Computer) closePCBrowser(ctx context.Context) {
	browser, err := computer.OpenPCBrowser(ctx)
	if err != nil {
		return
	}
	browser.Call(ctx, "", "Browser.close", nil, nil)
	browser.Close()
	deadline := time.Now().Add(pcBrowserStopLimit)
	for time.Now().Before(deadline) {
		connection, err := computer.runner.dial(ctx, computer.pcBrowserAddress())
		if err != nil {
			return
		}
		connection.Close()
		time.Sleep(200 * time.Millisecond)
	}
}

func (computer *Computer) openOrStartPCBrowser(ctx context.Context, botID string) (*cdp.Conn, error) {
	browser, err := computer.OpenPCBrowser(ctx)
	if !errors.Is(err, ErrPCBrowserClosed) {
		return browser, err
	}
	if err := computer.StartPCBrowser(ctx, botID); err != nil {
		return nil, err
	}
	return computer.OpenPCBrowser(ctx)
}

func (computer *Computer) lookAtPCBrowser(ctx context.Context, botID string) ([]byte, error) {
	browser, err := computer.openOrStartPCBrowser(ctx, botID)
	if err != nil {
		return nil, err
	}
	defer browser.Close()
	return pcbrowser.Screenshot(ctx, browser)
}

func (computer *Computer) actOnPCBrowser(ctx context.Context, botID string, action []string) error {
	browser, err := computer.openOrStartPCBrowser(ctx, botID)
	if err != nil {
		return err
	}
	defer browser.Close()
	return pcbrowser.Act(ctx, browser, action)
}

func ClosePCBrowsers(ctx context.Context, mikoFolder string) {
	dataFolder := filepath.Join(mikoFolder, PCDataFolderName)
	entries, err := os.ReadDir(dataFolder)
	if err != nil {
		return
	}
	closed := map[int]bool{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		for _, root := range dataFolderSpellings(mikoFolder, entry.Name()) {
			port := pcBrowserPort(root)
			if closed[port] {
				continue
			}
			closed[port] = true
			closeBrowserOnPort(ctx, port)
		}
	}
}

func dataFolderSpellings(mikoFolder string, workspace string) []string {
	native := filepath.Join(mikoFolder, PCDataFolderName, workspace)
	joined := joinOnPC(mikoFolder, PCDataFolderName+"/"+workspace)
	if native == joined {
		return []string{native}
	}
	return []string{native, joined}
}

func closeBrowserOnPort(ctx context.Context, port int) {
	var dialer net.Dialer
	dial := func(ctx context.Context, network string, address string) (net.Conn, error) {
		return dialer.DialContext(ctx, network, address)
	}
	browser, err := cdp.Connect(ctx, dial, net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return
	}
	defer browser.Close()
	browser.Call(ctx, "", "Browser.close", nil, nil)
}
