package background

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	Trigger         = "a background command ended"
	Timeout         = harness.BackgroundLimit
	wakeLines       = 20
	keptEndedPerBot = 10
)

const (
	stoppedByBot  = "bot"
	stoppedByUser = "user"
)

var ErrUnknownJob = errors.New("no such background command; list_background shows yours")

type Options struct {
	Wake       func(ctx context.Context, sessionID string, trigger string, text string)
	Changed    func(sessionID string)
	Now        func() time.Time
	Background func() context.Context
}

type Job struct {
	ID        string
	BotID     string
	SessionID string
	Label     string
	Line      string
	StartedAt time.Time
	EndedAt   time.Time
	Running   bool
	ExitCode  int
	Killed    bool
	StoppedBy string
}

type StartRequest struct {
	BotID     string
	SessionID string
	Label     string
	Machine   harness.Machine
	Command   harness.MachineCommand
}

type entry struct {
	job     Job
	process harness.MachineProcess
	ended   chan struct{}
	waiting int
}

type Service struct {
	options Options
	mutex   sync.Mutex
	lastID  int
	entries map[string]*entry
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.Background == nil {
		options.Background = context.Background
	}
	return &Service{options: options, entries: map[string]*entry{}}
}

func (service *Service) Start(ctx context.Context, request StartRequest) (Job, error) {
	_, job, err := service.start(ctx, request, false)
	return job, err
}

func (service *Service) start(ctx context.Context, request StartRequest, awaited bool) (*entry, Job, error) {
	if strings.TrimSpace(request.Command.Line) == "" {
		return nil, Job{}, errors.New("the command is empty")
	}
	request.Command.Timeout = Timeout
	process, err := request.Machine.Start(ctx, request.Command)
	if err != nil {
		return nil, Job{}, fmt.Errorf("start background command: %w", err)
	}
	started, job := service.adopt(request.BotID, request.SessionID, request.Label, request.Command.Line, process, awaited)
	return started, job, nil
}

func (service *Service) Adopt(botID string, sessionID string, label string, line string, process harness.MachineProcess) Job {
	_, job := service.adopt(botID, sessionID, label, line, process, false)
	return job
}

func (service *Service) adopt(botID string, sessionID string, label string, line string, process harness.MachineProcess, awaited bool) (*entry, Job) {
	service.mutex.Lock()
	service.lastID++
	adopted := &entry{process: process, ended: make(chan struct{}), job: Job{
		ID:        "job-" + strconv.Itoa(service.lastID),
		BotID:     botID,
		SessionID: sessionID,
		Label:     labelOrLine(label, line),
		Line:      line,
		StartedAt: service.options.Now(),
		Running:   true,
	}}
	if awaited {
		adopted.waiting = 1
	}
	service.entries[adopted.job.ID] = adopted
	job := adopted.job
	service.mutex.Unlock()
	go service.watch(adopted)
	service.changed(sessionID)
	return adopted, job
}

func (service *Service) changed(sessionID string) {
	if service.options.Changed != nil {
		service.options.Changed(sessionID)
	}
}

func labelOrLine(label string, line string) string {
	if label = strings.TrimSpace(label); label != "" {
		return label
	}
	return shorten(line, 60)
}

func (service *Service) watch(watched *entry) {
	<-watched.process.Done()
	exitCode := watched.process.ExitCode()
	service.mutex.Lock()
	watched.job.Running = false
	watched.job.ExitCode = exitCode
	watched.job.EndedAt = service.options.Now()
	ended := watched.job
	awaited := watched.waiting > 0
	service.forgetOldEndedLocked(ended.BotID)
	service.mutex.Unlock()
	close(watched.ended)
	service.changed(ended.SessionID)
	if !awaited {
		service.wakeAfter(ended, string(watched.process.Output()))
	}
}

func (service *Service) wakeAfter(ended Job, output string) {
	if service.options.Wake == nil || ended.Killed && ended.StoppedBy != stoppedByUser {
		return
	}
	text := endedText(ended, lastLines(output, wakeLines))
	if ended.StoppedBy == stoppedByUser {
		text = stoppedText(ended, lastLines(output, wakeLines))
	}
	service.options.Wake(service.options.Background(), ended.SessionID, Trigger, text)
}

func (service *Service) forgetOldEndedLocked(botID string) {
	ended := []*entry{}
	for _, each := range service.entries {
		if each.job.BotID == botID && !each.job.Running {
			ended = append(ended, each)
		}
	}
	for len(ended) > keptEndedPerBot {
		oldest := 0
		for index, each := range ended {
			if each.job.EndedAt.Before(ended[oldest].job.EndedAt) {
				oldest = index
			}
		}
		delete(service.entries, ended[oldest].job.ID)
		ended = append(ended[:oldest], ended[oldest+1:]...)
	}
}

func (service *Service) List(botID string) []Job {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	jobs := []Job{}
	for _, each := range service.entries {
		if each.job.BotID == botID {
			jobs = append(jobs, each.job)
		}
	}
	sortByStart(jobs)
	return jobs
}

func sortByStart(jobs []Job) {
	for index := 1; index < len(jobs); index++ {
		for back := index; back > 0 && jobs[back].StartedAt.Before(jobs[back-1].StartedAt); back-- {
			jobs[back], jobs[back-1] = jobs[back-1], jobs[back]
		}
	}
}

func (service *Service) Output(botID string, jobID string, lines int) (Job, string, error) {
	found, err := service.find(botID, jobID)
	if err != nil {
		return Job{}, "", err
	}
	service.mutex.Lock()
	job := found.job
	service.mutex.Unlock()
	return job, lastLines(string(found.process.Output()), lines), nil
}

func (service *Service) Kill(botID string, jobID string) (Job, error) {
	found, err := service.find(botID, jobID)
	if err != nil {
		return Job{}, err
	}
	return service.kill(found, stoppedByBot)
}

func (service *Service) StopForUser(sessionID string, jobID string) (Job, error) {
	service.mutex.Lock()
	found, exists := service.entries[strings.TrimSpace(jobID)]
	service.mutex.Unlock()
	if !exists || found.job.SessionID != sessionID {
		return Job{}, ErrUnknownJob
	}
	return service.kill(found, stoppedByUser)
}

func (service *Service) RunningIn(sessionID string) []Job {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	jobs := []Job{}
	for _, each := range service.entries {
		if each.job.SessionID == sessionID && each.job.Running {
			jobs = append(jobs, each.job)
		}
	}
	sortByStart(jobs)
	return jobs
}

func (service *Service) kill(found *entry, stoppedBy string) (Job, error) {
	service.mutex.Lock()
	if !found.job.Running {
		job := found.job
		service.mutex.Unlock()
		return job, nil
	}
	found.job.Killed = true
	found.job.StoppedBy = stoppedBy
	service.mutex.Unlock()
	found.process.Kill()
	<-found.ended
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return found.job, nil
}

func (service *Service) KillAllOf(botID string) {
	for _, job := range service.List(botID) {
		if job.Running {
			service.Kill(botID, job.ID)
		}
	}
}

func (service *Service) find(botID string, jobID string) (*entry, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	found, exists := service.entries[strings.TrimSpace(jobID)]
	if !exists || found.job.BotID != botID {
		return nil, ErrUnknownJob
	}
	return found, nil
}
