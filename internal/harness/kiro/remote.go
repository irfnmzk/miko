package kiro

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/acp"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/kiro/cloud"
	"github.com/irfnmzk/miko/internal/problem"
)

const placeSeparator = "@"

var (
	errMovedAway       = errors.New("the bot's computer changed since this kiro session started")
	errComputerAccount = problem.New("This cloud computer's Kiro account is out of credits, reserved or removed. Its bots can work again once the account is usable, or move them to another computer.")
)

type Cloud struct {
	ComputerOf func(ctx context.Context, folder string) (string, bool)
	AccountOf  func(ctx context.Context, computerID string) string
	Docker     func(ctx context.Context, computerID string) (cloud.Docker, error)
	Image      string
	ToolsURL   string
}

type place struct {
	accountID  string
	computerID string
}

func (where place) String() string {
	if where.computerID == "" {
		return where.accountID
	}
	return where.accountID + placeSeparator + where.computerID
}

func parsePlace(text string) place {
	accountID, computerID, _ := strings.Cut(text, placeSeparator)
	return place{accountID: accountID, computerID: computerID}
}

func (pool *Pool) placeFor(ctx context.Context, credential harness.Credential, folder string) (place, harness.Credential, error) {
	local := place{accountID: credential.AccountID}
	if pool.options.Cloud == nil {
		return local, credential, nil
	}
	computerID, onCloud := pool.options.Cloud.ComputerOf(ctx, folder)
	if !onCloud {
		return local, credential, nil
	}
	accountID := pool.options.Cloud.AccountOf(ctx, computerID)
	if accountID == hostAccountID {
		return local, credential, nil
	}
	shared, usable := pool.options.Accounts.Find(ctx, accountID)
	if !usable {
		return place{}, harness.Credential{}, errComputerAccount
	}
	return place{accountID: accountID, computerID: computerID}, shared, nil
}

func (pool *Pool) startIn(where place, credential harness.Credential) func(ctx context.Context) (*cloud.Running, error) {
	return func(ctx context.Context) (*cloud.Running, error) {
		docker, err := pool.options.Cloud.Docker(ctx, where.computerID)
		if err != nil {
			return nil, err
		}
		return cloud.Start(ctx, docker, cloud.Launch{
			Image: pool.options.Cloud.Image, AccountID: credential.AccountID, Key: credential.Key, ToolsURL: pool.options.Cloud.ToolsURL,
		})
	}
}

func (kiro *Kiro) isRemote() bool {
	return kiro.options.StartRemote != nil
}

func (kiro *Kiro) startProcess(ctx context.Context) (*acp.Process, error) {
	if kiro.isRemote() {
		running, err := kiro.options.StartRemote(ctx)
		if err != nil {
			return nil, err
		}
		kiro.setRemote(running)
		return acp.Attach(running.Pipe.Input, running.Pipe.Output, running.Close, kiro), nil
	}
	if kiro.options.BeforeStart != nil {
		kiro.options.BeforeStart(ctx)
	}
	command, _ := kiro.command()
	return acp.StartProcess(command, kiro.options.Arguments, kiro.options.Directory, kiro.options.Environment, kiro, kiro.options.Logs)
}

func (kiro *Kiro) setRemote(running *cloud.Running) {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	kiro.remote = running
}

func (kiro *Kiro) currentRemote() *cloud.Running {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	return kiro.remote
}

func (kiro *Kiro) prepareRemote(ctx context.Context, setup harness.Setup) (harness.Setup, error) {
	running := kiro.currentRemote()
	if running == nil {
		return setup, nil
	}
	if err := running.MakeFolder(ctx, setup.Cwd); err != nil {
		return harness.Setup{}, err
	}
	reachable := make([]harness.ToolServer, len(setup.ToolServers))
	for index, server := range setup.ToolServers {
		server.URL = running.ToolsURL
		reachable[index] = server
	}
	setup.ToolServers = reachable
	return setup, nil
}

func (kiro *Kiro) check() func() {
	if kiro.options.Checks == nil {
		return func() {}
	}
	kiro.options.Checks.Lock()
	return kiro.options.Checks.Unlock
}

func (kiro *Kiro) isRunning() bool {
	kiro.starting.Lock()
	defer kiro.starting.Unlock()
	return kiro.process != nil && !hasExited(kiro.process)
}

func (kiro *Kiro) hasSessions() bool {
	kiro.state.Lock()
	defer kiro.state.Unlock()
	return len(kiro.resumed) > 0
}

func (kiro *Kiro) stopAfterCheck(ctx context.Context) {
	if kiro.options.Checks == nil || kiro.hasSessions() {
		return
	}
	kiro.stopIfIdleNow(ctx, time.Now())
}

func remoteProblem(err error) error {
	return fmt.Errorf("start kiro on the cloud computer: %w", err)
}
