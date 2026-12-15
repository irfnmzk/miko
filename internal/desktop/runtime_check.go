package desktop

import (
	"context"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/problem"
)

const runtimeCheckTimeout = 20 * time.Second

type runtimeCheck struct {
	runtime string
	mutex   sync.Mutex
	checked bool
	problem string
}

func (check *runtimeCheck) refresh(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, runtimeCheckTimeout)
	defer cancel()
	found := describeRuntimeProblem(computer.New(computer.Options{Command: check.runtime}).Check(ctx))
	check.mutex.Lock()
	defer check.mutex.Unlock()
	check.checked = true
	check.problem = found
	return found
}

func (check *runtimeCheck) last() (bool, string) {
	check.mutex.Lock()
	defer check.mutex.Unlock()
	return check.checked, check.problem
}

func describeRuntimeProblem(err error) string {
	if err == nil {
		return ""
	}
	if message, known := problem.Message(err); known {
		return message
	}
	return err.Error()
}
