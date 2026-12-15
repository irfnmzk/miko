package computer

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os/exec"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	commandTimeout = 30 * time.Minute
	outputLimit    = 1 << 20
	runsFolder     = "/tmp/miko-runs"
	runScript      = `mkdir -p ` + runsFolder + ` && echo $$ > ` + runsFolder + `/"$3" && mkdir -p "$2" && cd "$2" && exec bash -c "$1"`
	killScript     = `kill -KILL -- -"$(cat ` + runsFolder + `/"$1")" 2>/dev/null; rm -f ` + runsFolder + `/"$1"`
)

type process struct {
	computer *Computer
	id       string
	command  *exec.Cmd
	output   *tailBuffer
	done     chan struct{}
	stop     context.CancelFunc
	exitCode int
	killing  sync.Once
}

func (computer *Computer) Start(ctx context.Context, request harness.MachineCommand) (harness.MachineProcess, error) {
	directory, err := computer.BoxPath(request.Directory)
	if err != nil {
		return nil, err
	}
	if err := computer.Ensure(ctx); err != nil {
		return nil, err
	}
	run := &process{computer: computer, id: newRunID(), output: newTailBuffer(outputLimit), done: make(chan struct{})}
	runCtx, stop := context.WithTimeout(context.Background(), commandTimeout)
	run.stop = stop
	run.command = exec.CommandContext(runCtx, computer.options.Command, computer.execArguments(request, directory, run.id)...)
	run.command.Stdout = run.output
	run.command.Stderr = run.output
	run.command.Cancel = func() error {
		computer.killRun(run.id)
		return run.command.Process.Kill()
	}
	if err := run.command.Start(); err != nil {
		stop()
		return nil, fmt.Errorf("run %q on the computer: %w", request.Line, dockerProblem(err, ""))
	}
	computer.track(run)
	go run.wait()
	return run, nil
}

func (computer *Computer) execArguments(request harness.MachineCommand, directory string, runID string) []string {
	arguments := []string{"exec"}
	for _, variable := range request.Environment {
		arguments = append(arguments, "--env", variable)
	}
	if botID, found := botOfBoxPath(directory); found {
		arguments = append(arguments, "--env", "MIKO_BOT_ID="+botID, "--env", "HOME="+BotHome(botID))
	}
	return append(arguments, computer.options.Name, "setsid", "--wait", "bash", "-c", runScript, "miko-run", request.Line, directory, runID)
}

func (run *process) wait() {
	err := run.command.Wait()
	run.exitCode = exitCodeOf(err)
	run.stop()
	run.computer.untrack(run)
	close(run.done)
}

func exitCodeOf(err error) int {
	if err == nil {
		return 0
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		return exitError.ExitCode()
	}
	return -1
}

func (run *process) Output() []byte {
	return run.output.Bytes()
}

func (run *process) Done() <-chan struct{} {
	return run.done
}

func (run *process) ExitCode() int {
	<-run.done
	return run.exitCode
}

func (run *process) Kill() {
	run.killing.Do(func() {
		select {
		case <-run.done:
			return
		default:
		}
		run.stop()
	})
	<-run.done
}

func (computer *Computer) killRun(runID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	computer.docker(ctx, nil, "exec", "--user", "root", computer.options.Name, "bash", "-c", killScript, "miko-kill", runID)
}

func (computer *Computer) track(run *process) {
	computer.runs.Lock()
	defer computer.runs.Unlock()
	computer.running[run.id] = run
}

func (computer *Computer) untrack(run *process) {
	computer.runs.Lock()
	defer computer.runs.Unlock()
	delete(computer.running, run.id)
}

func newRunID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
