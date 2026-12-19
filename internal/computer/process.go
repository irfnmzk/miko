package computer

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/harness"
)

const (
	commandTimeout = 30 * time.Minute
	outputLimit    = 1 << 20
	runsFolder     = "/tmp/miko-runs"
	runScript      = `mkdir -p ` + runsFolder + ` && echo $$ > ` + runsFolder + `/"$3" && mkdir -p "$2" && cd "$2" && exec bash -c "$1"`
	secretsScript  = `while IFS= read -r -d '' variable; do export "$variable"; done; exec bash -c '` + runScript + `' miko-run "$1" "$2" "$3" </dev/null`
	killScript     = `kill -KILL -- -"$(cat ` + runsFolder + `/"$1")" 2>/dev/null; rm -f ` + runsFolder + `/"$1"`
)

type process struct {
	computer *Computer
	id       string
	waitRun  func() error
	output   *tailBuffer
	done     chan struct{}
	stop     context.CancelFunc
	exitCode int
	killing  sync.Once
}

func (computer *Computer) Start(ctx context.Context, request harness.MachineCommand) (harness.MachineProcess, error) {
	if computer.options.PC {
		return computer.startOnPC(ctx, request)
	}
	directory, err := computer.BoxPath(request.Directory)
	if err != nil {
		return nil, err
	}
	if err := computer.Ensure(ctx); err != nil {
		return nil, err
	}
	computer.markUsed()
	run := &process{computer: computer, id: newRunID(), output: newTailBuffer(outputLimit), done: make(chan struct{})}
	runCtx, stop := context.WithTimeout(context.Background(), timeoutOf(request))
	run.stop = stop
	input := secretsInput(request.Secrets)
	wait, err := computer.runner.start(runCtx, input, computer.execArguments(request, directory, run.id, input), run.output, func() { computer.killRun(run.id) })
	if err != nil {
		stop()
		return nil, fmt.Errorf("run %q on the computer: %w", request.Line, computer.dockerProblem(err, ""))
	}
	run.waitRun = wait
	computer.track(run)
	go run.wait()
	return run, nil
}

func timeoutOf(request harness.MachineCommand) time.Duration {
	if request.Timeout > 0 {
		return request.Timeout
	}
	return commandTimeout
}

func (computer *Computer) execArguments(request harness.MachineCommand, directory string, runID string, input io.Reader) []string {
	environment := append([]string{}, request.Environment...)
	if botID, found := botOfBoxPath(directory); found {
		environment = append(environment, "MIKO_BOT_ID="+botID, "HOME="+BotHome(botID))
	}
	script := runScript
	if input != nil {
		script = secretsScript
	}
	run := execution{environment: environment, input: input}
	return computer.insideArguments(run, []string{"setsid", "--wait", "bash", "-c", script, "miko-run", request.Line, directory, runID})
}

func secretsInput(secrets []string) io.Reader {
	if len(secrets) == 0 {
		return nil
	}
	return strings.NewReader(strings.Join(secrets, "\x00") + "\x00")
}

func (run *process) wait() {
	err := run.waitRun()
	run.exitCode = exitCodeOf(err)
	run.stop()
	run.computer.untrack(run)
	close(run.done)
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
	computer.inside(ctx, nil, execution{root: true}, "bash", "-c", killScript, "miko-kill", runID)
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
