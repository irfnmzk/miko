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
	cloudJoinTimeout   = time.Minute
	cloudJoinCheck     = 100 * time.Millisecond
	cloudRetryAfter    = time.Minute
)

var (
	errCloudOff          = fmt.Errorf("%w: %w", computer.ErrOffline, problem.New("Kiro cloud isn't available."))
	errCloudFixedSize    = problem.New("A Kiro cloud computer's size can't be changed.")
	errNoSharedHost      = problem.New("Each Kiro cloud computer has its own sandbox.")
	errCloudNeedsAddress = problem.New("Kiro cloud computers connect to miko over the internet, so miko needs a public https address. Start miko with --url https://…, then try again.")
	errCloudNotJoinedYet = fmt.Errorf("%w: %w", computer.ErrOffline, problem.New("The Kiro sandbox started, but its computer couldn't connect to miko's address."))
)

type Cloud struct {
	Docker []string
	Create func(ctx context.Context, ownerID string) (sandboxID string, accountID string, err error)
	Dial   func(ctx context.Context, sandboxID string, accountID string) (net.Conn, error)
	Delete func(ctx context.Context, sandboxID string, accountID string) error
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
		return service.wakeCloudComputer(ctx, record.ID, progress)
	}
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
		return errCloudNotJoinedYet
	}
	progress("Starting the Kiro sandbox…")
	host, release, err := service.OpenSandbox(ctx, computerID)
	if err != nil {
		return err
	}
	defer release()
	if err := service.startInSandbox(ctx, host, computerID, server, progress); err != nil {
		return err
	}
	progress("Connecting…")
	return service.waitUntilConnected(ctx, computerID)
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

func (service *Service) startInSandbox(ctx context.Context, host *computer.Host, computerID string, server string, progress computer.Progress) error {
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return err
	}
	token, err := service.newJoinToken(ctx, record)
	if err != nil {
		return err
	}
	name := service.containerName(record)
	wanted := computer.AgentContainer{Name: name, Volume: name + "-home", Image: service.options.Image, Server: server, JoinToken: token}
	if err := host.StartAgent(ctx, wanted, progress); err != nil {
		return cloudProblem(err)
	}
	return nil
}

func (service *Service) waitUntilConnected(ctx context.Context, computerID string) error {
	ctx, cancel := context.WithTimeout(ctx, cloudJoinTimeout)
	defer cancel()
	ticker := time.NewTicker(cloudJoinCheck)
	defer ticker.Stop()
	for !service.isConnected(computerID) {
		select {
		case <-ctx.Done():
			service.rememberFailedJoin(computerID)
			return errCloudNotJoinedYet
		case <-ticker.C:
		}
	}
	return nil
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
	if err := service.options.Cloud.Delete(ctx, record.SandboxID, record.SandboxAccount); err != nil {
		return problem.New(fmt.Sprintf("Couldn't delete the computer's Kiro sandbox: %s", describe(err)))
	}
	return nil
}

func (service *Service) isCloudComputer(computerID string) bool {
	record, err := service.options.Store.Computer(service.watching, computerID)
	return err == nil && onCloud(record)
}
