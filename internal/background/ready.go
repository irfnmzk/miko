package background

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	DefaultReadyWait = 30 * time.Second
	MaxReadyWait     = time.Minute
	readyCheckEvery  = 200 * time.Millisecond
	portTriesASecond = 2
	portCheckTimeout = 10 * time.Second
	readyLines       = 20
)

type ReadyState string

const (
	ReadyNow   ReadyState = "ready"
	ReadyEnded ReadyState = "ended"
	ReadyLate  ReadyState = "late"
)

var ErrPortTaken = errors.New("something already answers on this port; use it if it is what you need, or stop it first (list_background shows your commands)")

type Ready struct {
	Port   int
	Text   string
	Within time.Duration
}

type AwaitRequest struct {
	BotID     string
	SessionID string
	JobID     string
	Lines     int
	Machine   harness.Machine
	Ready     Ready
}

type ReadyResult struct {
	Job    Job
	State  ReadyState
	Output string
}

func (service *Service) StartAndAwaitReady(ctx context.Context, request StartRequest, ready Ready) (ReadyResult, error) {
	if ready.Port > 0 {
		taken, err := portAnswers(ctx, request.Machine, ready.Port)
		if err != nil {
			return ReadyResult{}, err
		}
		if taken {
			return ReadyResult{}, fmt.Errorf("port %d: %w", ready.Port, ErrPortTaken)
		}
	}
	started, _, err := service.start(ctx, request, true)
	if err != nil {
		return ReadyResult{}, err
	}
	state, err := awaitReady(ctx, started, request.Machine, ready)
	return service.readyResult(started, state, readyLines, true), err
}

func (service *Service) AwaitReady(ctx context.Context, request AwaitRequest) (ReadyResult, error) {
	found, err := service.find(request.BotID, request.JobID)
	if err != nil {
		return ReadyResult{}, err
	}
	ownChat := service.beginWaiting(found, request.SessionID)
	state, err := awaitReady(ctx, found, request.Machine, request.Ready)
	return service.readyResult(found, state, request.Lines, ownChat), err
}

func (service *Service) beginWaiting(awaited *entry, sessionID string) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if awaited.job.SessionID != sessionID {
		return false
	}
	awaited.waiting++
	return true
}

func (service *Service) readyResult(awaited *entry, state ReadyState, lines int, wasWaiting bool) ReadyResult {
	service.mutex.Lock()
	if wasWaiting {
		awaited.waiting--
	}
	job := awaited.job
	service.mutex.Unlock()
	if !job.Running {
		state = ReadyEnded
	}
	return ReadyResult{Job: job, State: state, Output: lastLines(string(awaited.process.Output()), lines)}
}

func awaitReady(ctx context.Context, started *entry, machine harness.Machine, ready Ready) (ReadyState, error) {
	ctx, cancel := context.WithTimeout(ctx, ready.Within)
	defer cancel()
	portOpen := ready.Port == 0
	var portChecked <-chan struct{}
	var check harness.MachineProcess
	if !portOpen {
		var err error
		check, err = startPortCheck(ctx, machine, ready.Port, triesWithin(ready.Within), ready.Within+portCheckTimeout)
		if err != nil {
			return ReadyLate, fmt.Errorf("%s is running, but checking its port failed: %w", started.job.ID, err)
		}
		defer check.Kill()
		portChecked = check.Done()
	}
	ticker := time.NewTicker(readyCheckEvery)
	defer ticker.Stop()
	for {
		if portOpen && strings.Contains(string(started.process.Output()), ready.Text) {
			return ReadyNow, nil
		}
		select {
		case <-started.ended:
			return ReadyEnded, nil
		case <-ctx.Done():
			return ReadyLate, nil
		case <-portChecked:
			portOpen = check.ExitCode() == 0
			portChecked = nil
		case <-ticker.C:
		}
	}
}

func portAnswers(ctx context.Context, machine harness.Machine, port int) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, portCheckTimeout)
	defer cancel()
	check, err := startPortCheck(ctx, machine, port, 1, portCheckTimeout)
	if err != nil {
		return false, fmt.Errorf("check port %d: %w", port, err)
	}
	defer check.Kill()
	select {
	case <-check.Done():
		return check.ExitCode() == 0, nil
	case <-ctx.Done():
		return false, fmt.Errorf("check port %d: %w", port, ctx.Err())
	}
}

func triesWithin(length time.Duration) int {
	return max(1, int(length.Seconds()*portTriesASecond))
}

func startPortCheck(ctx context.Context, machine harness.Machine, port int, tries int, timeout time.Duration) (harness.MachineProcess, error) {
	return machine.Start(ctx, harness.MachineCommand{
		Line:        portCheckLine(port, tries),
		WindowsLine: portCheckWindowsLine(port, tries),
		Timeout:     timeout,
	})
}

func portCheckLine(port int, tries int) string {
	return fmt.Sprintf("for ((try = 1; try <= %d; try++)); do (exec 3<>/dev/tcp/localhost/%d) 2>/dev/null && exit 0; ((try < %d)) && sleep 0.5; done; exit 1", tries, port, tries)
}

func portCheckWindowsLine(port int, tries int) string {
	return fmt.Sprintf("foreach ($try in 1..%d) { try { (New-Object Net.Sockets.TcpClient('localhost', %d)).Dispose(); exit 0 } catch { if ($try -lt %d) { Start-Sleep -Milliseconds 500 } } }; exit 1", tries, port, tries)
}
