package fleet

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	cloudHost          = "Kiro cloud"
	cloudUser          = "root"
	cloudDialTimeout   = time.Minute
	cloudCreateTimeout = 2 * time.Minute
	cloudDeleteTimeout = time.Minute
	cloudJoinTimeout   = 30 * time.Second
	cloudJoinCheck     = 100 * time.Millisecond
	cloudRetryAfter    = time.Minute
)

var (
	errCloudOff          = fmt.Errorf("%w: %w", computer.ErrOffline, problem.New("Kiro cloud isn't available."))
	errCloudFixedSize    = problem.New("A Kiro cloud computer's size can't be changed.")
	errNoSharedHost      = problem.New("Each Kiro cloud computer has its own sandbox.")
	errCloudNeedsAddress = problem.New("Kiro cloud computers connect to miko over the internet, so miko needs a public https address. Start miko with --url https://…, then try again.")
)

type Cloud struct {
	Docker []string
	Create func(ctx context.Context, ownerID string) (sandboxID string, accountID string, err error)
	Dial   func(ctx context.Context, sandboxID string, accountID string) (net.Conn, error)
	Delete func(ctx context.Context, sandboxID string, accountID string) error
	IsGone func(err error) bool
	Setup  func(ctx context.Context, opened *computer.Computer) error
}

func (service *Service) cloudOn() bool {
	return service.options.Cloud != nil
}

func isMachineOff(err error) bool {
	return errors.Is(err, errLocalOff) || errors.Is(err, errCloudOff)
}

func onCloud(record store.Computer) bool {
	return record.MachineID == store.CloudMachineID
}

func (service *Service) machineOff(machine store.Machine) bool {
	switch api.MachineKind(machine.Kind) {
	case api.MachineLocal:
		return service.options.LocalOff
	case api.MachineCloud:
		return !service.cloudOn()
	}
	return false
}

func (service *Service) cloudOptions(record store.Computer) (computer.Options, error) {
	if !service.cloudOn() {
		return computer.Options{}, errCloudOff
	}
	options, err := service.standaloneOptions(record)
	if err != nil {
		return computer.Options{}, err
	}
	options.SSH.CurrentHostKey = func(ctx context.Context) (string, error) {
		current, err := service.options.Store.Computer(ctx, record.ID)
		return current.HostKey, err
	}
	options.Connected = func() bool { return service.isConnected(record.ID) }
	options.Wake = func(ctx context.Context, progress computer.Progress) error {
		if service.isConnected(record.ID) {
			return nil
		}
		err := service.wakeCloudComputer(ctx, record.ID, func(step string) {
			service.setCloudStep(record.ID, step)
			progress(step)
		})
		service.finishCloudWake(record.ID, err)
		return err
	}
	options.IdleAfter = cloudIdleAfter
	options.BeforeStop = func(ctx context.Context) bool { return service.readyToSleep(ctx, record.ID) }
	options.Sleep = func(ctx context.Context) error { return service.finishSleep(ctx, record.ID) }
	return options, nil
}

func (service *Service) wakeCloudComputer(ctx context.Context, computerID string, progress computer.Progress) error {
	if service.isConnected(computerID) {
		return nil
	}
	server, err := checkServer(service.options.PublicURL)
	if err != nil {
		return errCloudNeedsAddress
	}
	if service.failedToJoinRecently(computerID) {
		return notJoinedProblem(server)
	}
	if service.cloudStateOf(computerID).Step == "" {
		progress(wakingStep)
	}
	host, release, err := service.OpenSandbox(ctx, computerID)
	if err != nil {
		return err
	}
	defer release()
	for _, fresh := range []bool{false, true} {
		if err := service.startInSandbox(ctx, host, computerID, server, fresh, progress); err != nil {
			return err
		}
		progress("Connecting…")
		if service.waitUntilConnected(ctx, computerID) {
			progress("Starting Docker…")
			service.setUpCloudComputer(ctx, computerID)
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	service.rememberFailedJoin(computerID)
	return notJoinedProblem(server)
}

func (service *Service) addSandbox(ctx context.Context, record store.Computer) (store.Computer, error) {
	ctx, cancel := context.WithTimeout(ctx, cloudCreateTimeout)
	defer cancel()
	sandboxID, accountID, err := service.options.Cloud.Create(ctx, record.OwnerID)
	if err != nil {
		return record, cloudProblem(err)
	}
	created := record
	created.SandboxID, created.SandboxAccount = sandboxID, accountID
	created.UpdatedAt = service.options.Now()
	target, err := service.sandboxTarget(created)
	if err == nil {
		created.SandboxHostKey, err = computer.FetchHostKey(ctx, target)
	}
	if err == nil {
		err = service.options.Store.UpdateComputer(ctx, created)
	}
	if err != nil {
		if deleteErr := service.deleteSandbox(ctx, created); deleteErr != nil {
			log.Print(deleteErr)
		}
		return record, cloudProblem(err)
	}
	return created, nil
}

func (service *Service) dropSandbox(ctx context.Context, record store.Computer) {
	if err := service.removeSandbox(ctx, record); err != nil {
		log.Printf("sandbox %s of computer %s stays: %v", record.SandboxID, record.ID, err)
	}
}

func cloudProblem(err error) error {
	return fmt.Errorf("%w: %w", computer.ErrOffline, problem.New(fmt.Sprintf("Kiro cloud isn't available: %s", describe(err))))
}

func (service *Service) startInSandbox(ctx context.Context, host *computer.Host, computerID string, server string, fresh bool, progress computer.Progress) error {
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return err
	}
	token, err := service.newJoinToken(ctx, record)
	if err != nil {
		return err
	}
	name := service.containerName(record)
	wanted := computer.AgentContainer{Name: name, Volume: name + "-home", Image: service.options.Image, Server: server, JoinToken: token, Fresh: fresh, Privileged: true, DockerVolume: dockerVolume(name)}
	created, err := host.StartAgent(ctx, wanted, progress)
	if err != nil {
		return cloudProblem(err)
	}
	if created {
		return service.forgetHomesOn(ctx, computerID)
	}
	return nil
}

func (service *Service) waitUntilConnected(ctx context.Context, computerID string) bool {
	ctx, cancel := context.WithTimeout(ctx, cloudJoinTimeout)
	defer cancel()
	ticker := time.NewTicker(cloudJoinCheck)
	defer ticker.Stop()
	for !service.isConnected(computerID) {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}
	}
	return true
}

func (service *Service) sandboxTarget(record store.Computer) (computer.SSHTarget, error) {
	signer, err := service.signer()
	if err != nil {
		return computer.SSHTarget{}, err
	}
	dial := func(ctx context.Context) (net.Conn, error) {
		return service.options.Cloud.Dial(ctx, record.SandboxID, record.SandboxAccount)
	}
	return computer.SSHTarget{Host: cloudHost, Port: defaultSSHPort, User: cloudUser, HostKey: record.SandboxHostKey, Signer: signer, Dial: dial, Timeout: cloudDialTimeout}, nil
}

func (service *Service) removeSandbox(ctx context.Context, record store.Computer) error {
	if !service.cloudOn() || record.SandboxID == "" {
		return nil
	}
	service.closeSandbox(record.ID)
	return service.deleteSandbox(ctx, record)
}

func (service *Service) deleteSandbox(ctx context.Context, record store.Computer) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cloudDeleteTimeout)
	defer cancel()
	err := service.options.Cloud.Delete(ctx, record.SandboxID, record.SandboxAccount)
	if err != nil && !service.options.Cloud.IsGone(err) {
		return problem.New(fmt.Sprintf("Couldn't delete the computer's Kiro sandbox: %s", describe(err)))
	}
	return nil
}

func (service *Service) isCloudComputer(computerID string) bool {
	record, err := service.options.Store.Computer(service.watching, computerID)
	return err == nil && onCloud(record)
}
