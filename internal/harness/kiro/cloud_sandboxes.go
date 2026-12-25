package kiro

import (
	"context"
	"errors"
	"net"
	"os"

	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/harness/kiro/cloud"
)

type CloudSandboxes struct {
	pool      *Pool
	sandboxes *cloud.Sandboxes
}

func NewCloudSandboxes(pool *Pool) *CloudSandboxes {
	agent := pool.options.Agent
	command, _ := New(agent).command()
	return &CloudSandboxes{pool: pool, sandboxes: cloud.NewSandboxes(cloud.Options{
		Command: command, Arguments: agent.Arguments, Directory: agent.Directory, Logs: agent.Logs, BeforeStart: pool.makeRoom, Queue: agent.Checks,
	})}
}

func (boxes *CloudSandboxes) Create(ctx context.Context, owner string) (sandboxID string, accountID string, err error) {
	credential, err := boxes.pool.options.Accounts.Place(ctx, owner)
	if err != nil {
		return "", "", err
	}
	sandboxID, err = boxes.sandboxes.Create(ctx, boxes.pool.environmentOf(credential))
	return sandboxID, credential.AccountID, err
}

func (boxes *CloudSandboxes) Dial(ctx context.Context, sandboxID string, accountID string) (net.Conn, error) {
	credential, usable := boxes.pool.options.Accounts.Keep(ctx, accountID)
	if !usable {
		return nil, errAccountUnavailable
	}
	return boxes.sandboxes.Dial(ctx, boxes.pool.environmentOf(credential), sandboxID)
}

func (boxes *CloudSandboxes) Delete(ctx context.Context, sandboxID string, accountID string) error {
	credential, usable := boxes.pool.options.Accounts.Keep(ctx, accountID)
	if !usable {
		return errAccountUnavailable
	}
	return boxes.sandboxes.Delete(ctx, boxes.pool.environmentOf(credential), sandboxID)
}

func (pool *Pool) environmentOf(credential harness.Credential) []string {
	if credential.AccountID == hostAccountID {
		return pool.options.Agent.Environment
	}
	folder := pool.dataFolder(credential.AccountID)
	os.MkdirAll(folder, 0o700)
	return pool.agentOptions(credential.Key, folder).Environment
}

func IsSandboxGone(err error) bool {
	return errors.Is(err, cloud.ErrSandboxGone) || errors.Is(err, errAccountUnavailable)
}
