package fleet

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	DefaultCPUs     = 2
	DefaultMemoryMB = 4096
	minCPUs         = 0.5
	maxCPUs         = 64
	minMemoryMB     = 512
	maxMemoryMB     = 256 * 1024
)

var computerNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

func (service *Service) Computers(ctx context.Context) ([]api.Computer, error) {
	records, err := service.options.Store.Computers(ctx)
	if err != nil {
		return nil, err
	}
	hidden := service.hiddenMachines()
	computers := make([]api.Computer, 0, len(records))
	for _, record := range records {
		if service.hidden(record, hidden) || !service.visibleTo(ctx, record) {
			continue
		}
		summary, err := service.summary(ctx, record)
		if err != nil {
			return nil, err
		}
		computers = append(computers, summary)
	}
	return computers, nil
}

func (service *Service) hiddenMachines() map[string]bool {
	return map[string]bool{store.LocalMachineID: service.options.LocalOff, store.CloudMachineID: !service.cloudOn()}
}

func (service *Service) summary(ctx context.Context, record store.Computer) (api.Computer, error) {
	botIDs, err := service.options.Store.BotsOnComputer(ctx, record.ID)
	if err != nil {
		return api.Computer{}, err
	}
	return api.Computer{
		ID: record.ID, OwnerID: record.OwnerID, Name: record.Name, MachineID: record.MachineID, Standalone: record.Standalone(), PC: record.PC(),
		CPUs: record.CPUs, MemoryMB: record.MemoryMB, Status: service.status(record),
		Outdated: record.Standalone() && record.AgentImage != "" && record.AgentImage != service.imageTag(),
		Problem:  service.problemOf(record),
		Step:     service.cloudStateOf(record.ID).Step,
		BotIDs:   botIDs, CreatedAt: record.CreatedAt.UTC().Format(time.RFC3339Nano),
	}, nil
}

func (service *Service) problemOf(record store.Computer) string {
	if problem := service.cloudStateOf(record.ID).Problem; problem != "" {
		return problem
	}
	return service.refusal(record.ID)
}

func (service *Service) status(record store.Computer) api.ComputerStatus {
	if record.Archived() {
		return api.ComputerArchived
	}
	if record.PC() {
		return service.pcStatus(record)
	}
	if onCloud(record) && !record.Released() {
		return service.cloudStatus(record)
	}
	if !record.Standalone() {
		if record.Released() {
			return api.ComputerReleased
		}
		return api.ComputerActive
	}
	if record.HostKey == "" {
		return api.ComputerWaiting
	}
	if service.isConnected(record.ID) {
		return api.ComputerOnline
	}
	return api.ComputerOffline
}

type NewComputer struct {
	OwnerID   string
	Name      string
	MachineID string
	CPUs      float64
	MemoryMB  int
}

func (request NewComputer) sized() NewComputer {
	if request.MachineID == store.CloudMachineID {
		request.CPUs, request.MemoryMB = 0, 0
	}
	return request
}

func (service *Service) CheckNewComputer(ctx context.Context, request NewComputer) (store.Machine, error) {
	if err := checkComputerName(request.Name); err != nil {
		return store.Machine{}, err
	}
	if _, err := service.options.Store.ComputerByName(ctx, request.Name); err == nil {
		return store.Machine{}, problem.New(fmt.Sprintf("A computer named %s already exists.", request.Name))
	}
	machine, err := service.options.Store.Machine(ctx, request.MachineID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && service.machineOff(machine)) {
		return store.Machine{}, problem.New("That machine doesn't exist.")
	}
	if err != nil {
		return store.Machine{}, err
	}
	if machine.ID != store.CloudMachineID {
		if err := checkLimits(request.CPUs, request.MemoryMB); err != nil {
			return store.Machine{}, err
		}
	} else if _, err := checkServer(service.options.PublicURL); err != nil {
		return store.Machine{}, errCloudNeedsAddress
	}
	quota := quotaChange{ownerID: request.OwnerID, cpus: request.CPUs, memoryMB: request.MemoryMB, addsComputer: true}
	if err := service.checkQuota(ctx, quota); err != nil {
		return store.Machine{}, err
	}
	return machine, service.checkRoom(ctx, machine, "", request.CPUs, request.MemoryMB)
}

func (service *Service) CreateComputer(ctx context.Context, request NewComputer, progress computer.Progress) (api.Computer, error) {
	request = request.sized()
	if _, err := service.CheckNewComputer(ctx, request); err != nil {
		return api.Computer{}, err
	}
	now := service.options.Now()
	record := store.Computer{ID: newID(), OwnerID: request.OwnerID, Name: request.Name, MachineID: request.MachineID, CPUs: request.CPUs, MemoryMB: request.MemoryMB, CreatedAt: now, UpdatedAt: now}
	if err := service.options.Store.CreateComputer(ctx, record); err != nil {
		return api.Computer{}, err
	}
	if onCloud(record) {
		service.publishChanged()
		go service.bringUpCloud(record.ID)
		return service.summary(ctx, record)
	}
	if err := service.bringUp(ctx, record.ID, progress); err != nil {
		service.undoCreate(ctx, record.ID)
		return api.Computer{}, err
	}
	service.publishChanged()
	return service.summary(ctx, record)
}

func (service *Service) bringUp(ctx context.Context, computerID string, progress computer.Progress) error {
	opened, err := service.computer(ctx, computerID)
	if err != nil {
		return err
	}
	return opened.EnsureWithProgress(ctx, progress)
}

func (service *Service) undoCreate(ctx context.Context, computerID string) {
	ctx = context.WithoutCancel(ctx)
	if record, err := service.options.Store.Computer(ctx, computerID); err == nil {
		service.dropSandbox(ctx, record)
	}
	service.forget(computerID)
	service.dropTunnel(computerID)
	service.options.Store.DeleteComputer(ctx, computerID)
}

func checkComputerName(name string) error {
	if !computerNamePattern.MatchString(name) {
		return problem.New("A computer name uses lowercase letters, digits and dashes, up to 40 characters, like builds or web-2.")
	}
	return nil
}

func checkLimits(cpus float64, memoryMB int) error {
	if cpus < minCPUs || cpus > maxCPUs {
		return problem.New(fmt.Sprintf("CPUs must be between %g and %g.", float64(minCPUs), float64(maxCPUs)))
	}
	if memoryMB < minMemoryMB || memoryMB > maxMemoryMB {
		return problem.New(fmt.Sprintf("Memory must be between %d MB and %d GB.", minMemoryMB, maxMemoryMB/1024))
	}
	return nil
}

func (service *Service) Resize(ctx context.Context, computerID string, cpus float64, memoryMB int) (api.Computer, error) {
	record, err := service.ownComputer(ctx, computerID)
	if err != nil {
		return api.Computer{}, err
	}
	if record.Standalone() {
		return api.Computer{}, problem.New("A standalone computer's limits are set where it runs.")
	}
	if record.PC() {
		return api.Computer{}, errPCHasNoLimits
	}
	if onCloud(record) {
		return api.Computer{}, errCloudFixedSize
	}
	if err := checkLimits(cpus, memoryMB); err != nil {
		return api.Computer{}, err
	}
	if !record.Released() {
		if err := service.checkQuota(ctx, quotaChange{ownerID: record.OwnerID, exceptID: record.ID, cpus: cpus, memoryMB: memoryMB, addsComputer: true}); err != nil {
			return api.Computer{}, err
		}
	}
	if err := service.checkMachineRoom(ctx, record, cpus, memoryMB); err != nil {
		return api.Computer{}, err
	}
	if !record.Released() {
		opened, err := service.computer(ctx, record.ID)
		if err != nil {
			return api.Computer{}, err
		}
		if err := opened.Resize(ctx, cpus, memoryMB); err != nil {
			return api.Computer{}, err
		}
	}
	record.CPUs, record.MemoryMB, record.UpdatedAt = cpus, memoryMB, service.options.Now()
	if err := service.options.Store.UpdateComputer(ctx, record); err != nil {
		return api.Computer{}, err
	}
	service.publishChanged()
	return service.summary(ctx, record)
}

func (service *Service) checkMachineRoom(ctx context.Context, record store.Computer, cpus float64, memoryMB int) error {
	machine, err := service.options.Store.Machine(ctx, record.MachineID)
	if err != nil {
		return err
	}
	return service.checkRoom(ctx, machine, record.ID, cpus, memoryMB)
}

func (service *Service) removeContainerAndVolume(ctx context.Context, record store.Computer) error {
	if onCloud(record) {
		return service.removeSandbox(ctx, record)
	}
	if !record.Released() {
		if err := service.removeContainer(ctx, record.ID); err != nil {
			return err
		}
	}
	opened, err := service.computer(ctx, record.ID)
	if isMachineOff(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := opened.RemoveVolume(ctx); err != nil {
		return problem.New(fmt.Sprintf("Couldn't remove the computer's volume: %s", describe(err)))
	}
	return nil
}

func (service *Service) removeForRelease(ctx context.Context, record store.Computer) error {
	if !onCloud(record) {
		return service.removeContainer(ctx, record.ID)
	}
	if err := service.removeSandbox(ctx, record); err != nil {
		return err
	}
	service.dropTunnel(record.ID)
	return nil
}

func (service *Service) removeContainer(ctx context.Context, computerID string) error {
	opened, err := service.computer(ctx, computerID)
	if isMachineOff(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := opened.Remove(ctx); err != nil {
		return problem.New(fmt.Sprintf("Couldn't remove the computer's container: %s", describe(err)))
	}
	return nil
}

func (service *Service) Release(ctx context.Context, botID string) error {
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil {
		return err
	}
	if computerID == "" {
		return nil
	}
	if service.botBusy(ctx, botID) {
		return problem.New("The bot is working. Release its computer when it's done.")
	}
	if err := service.SaveBot(ctx, botID); err != nil {
		return problem.New(fmt.Sprintf("Couldn't save the bot's files before releasing its computer: %s", describe(err)))
	}
	service.forgetRestored(botID)
	if err := service.options.Store.SetBotComputer(ctx, botID, ""); err != nil {
		return err
	}
	service.botChanged(ctx, botID)
	if err := service.retireIfEmpty(ctx, computerID); err != nil {
		return err
	}
	service.publishChanged()
	return nil
}

func (service *Service) retireIfEmpty(ctx context.Context, computerID string) error {
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return err
	}
	remaining, err := service.options.Store.BotsOnComputer(ctx, computerID)
	if err != nil || len(remaining) > 0 || record.Standalone() || record.PC() {
		return err
	}
	if err := service.removeForRelease(ctx, record); err != nil {
		return err
	}
	service.forget(computerID)
	record.SandboxID = ""
	record.ReleasedAt = service.options.Now()
	record.UpdatedAt = record.ReleasedAt
	return service.options.Store.UpdateComputer(ctx, record)
}

func (service *Service) Assign(ctx context.Context, botID string, computerID string, progress computer.Progress) error {
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return err
	}
	if record.Released() {
		if err := service.checkQuota(ctx, quotaChange{ownerID: record.OwnerID, cpus: record.CPUs, memoryMB: record.MemoryMB, addsComputer: true}); err != nil {
			return err
		}
		if err := service.checkMachineRoom(ctx, record, record.CPUs, record.MemoryMB); err != nil {
			return err
		}
		record.ReleasedAt = time.Time{}
		record.UpdatedAt = service.options.Now()
		if err := service.options.Store.UpdateComputer(ctx, record); err != nil {
			return err
		}
	}
	opened, err := service.computer(ctx, computerID)
	if err != nil {
		return err
	}
	if err := opened.EnsureWithProgress(ctx, progress); err != nil {
		return err
	}
	return service.MoveAndWait(ctx, botID, computerID, progress)
}

func (service *Service) Describe(ctx context.Context, computerID string) (string, error) {
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return "", err
	}
	if record.PC() {
		return service.describePCWithHome(ctx, record), nil
	}
	if onCloud(record) {
		return cloudDescription(record.Name), nil
	}
	place := "standalone"
	if !record.Standalone() {
		machine, err := service.options.Store.Machine(ctx, record.MachineID)
		if err != nil {
			return "", err
		}
		place = "on " + machine.Name
	}
	return fmt.Sprintf("%s %s · %s", record.Name, place, LimitsText(record.CPUs, record.MemoryMB)), nil
}

func LimitsText(cpus float64, memoryMB int) string {
	if cpus == 0 && memoryMB == 0 {
		return "no limits"
	}
	return fmt.Sprintf("%g CPU · %g GB", cpus, float64(memoryMB)/1024)
}

func (service *Service) imageTag() string {
	_, tag, _ := strings.Cut(service.options.Image, ":")
	return tag
}
