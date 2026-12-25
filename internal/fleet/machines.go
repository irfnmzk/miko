package fleet

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	defaultSSHPort    = 22
	maxName           = 60
	authorizedKeysTip = `mkdir -p ~/.ssh && chmod 700 ~/.ssh && echo '%s' >> ~/.ssh/authorized_keys && chmod 600 ~/.ssh/authorized_keys`
)

func (service *Service) Machines(ctx context.Context) ([]api.Machine, error) {
	records, err := service.options.Store.Machines(ctx)
	if err != nil {
		return nil, err
	}
	machines := make([]api.Machine, 0, len(records))
	for _, record := range records {
		if service.machineOff(record) {
			continue
		}
		assigned, err := service.assigned(ctx, record.ID)
		if err != nil {
			return nil, err
		}
		room, err := service.Room(ctx, record, "")
		if err != nil {
			return nil, err
		}
		summary := machineToAPI(record, assigned)
		summary.RoomCPUs, summary.RoomMemoryMB = roundDown(room.CPUs), room.MemoryMB
		machines = append(machines, summary)
	}
	return machines, nil
}

func (service *Service) assigned(ctx context.Context, machineID string) (computer.Capacity, error) {
	records, err := service.options.Store.ComputersOnMachine(ctx, machineID)
	if err != nil {
		return computer.Capacity{}, err
	}
	total := computer.Capacity{}
	for _, record := range records {
		if record.Released() {
			continue
		}
		total.CPUs += record.CPUs
		total.MemoryMB += record.MemoryMB
	}
	return total, nil
}

func machineToAPI(record store.Machine, assigned computer.Capacity) api.Machine {
	return api.Machine{
		ID: record.ID, Name: record.Name, Kind: api.MachineKind(record.Kind), Host: record.Host, Port: record.Port,
		User: record.Username, Runtime: record.Runtime, Fingerprint: fingerprint(record.HostKey),
		CPUs: record.CPUs, MemoryMB: record.MemoryMB, AssignedCPUs: assigned.CPUs, AssignedMemoryMB: assigned.MemoryMB,
		CreatedAt: record.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (service *Service) Access() (api.MachineAccess, error) {
	publicKey, err := service.publicKey()
	if err != nil {
		return api.MachineAccess{}, err
	}
	return api.MachineAccess{PublicKey: publicKey, Command: fmt.Sprintf(authorizedKeysTip, publicKey)}, nil
}

func (service *Service) Scan(ctx context.Context, request api.ScanMachineRequest) (api.ScanMachineResponse, error) {
	host, port, err := checkAddress(request.Host, request.Port)
	if err != nil {
		return api.ScanMachineResponse{}, err
	}
	signer, err := service.signer()
	if err != nil {
		return api.ScanMachineResponse{}, err
	}
	hostKey, err := computer.FetchHostKey(ctx, computer.SSHTarget{Host: host, Port: port, Signer: signer})
	if err != nil {
		return api.ScanMachineResponse{}, problem.New(fmt.Sprintf("Can't reach %s on port %d: %v", host, port, err))
	}
	return api.ScanMachineResponse{HostKey: hostKey, Fingerprint: fingerprint(hostKey)}, nil
}

func (service *Service) CreateMachine(ctx context.Context, request api.CreateMachineRequest) (api.Machine, error) {
	record, err := service.newMachine(request)
	if err != nil {
		return api.Machine{}, err
	}
	host, err := service.host(ctx, record)
	if err != nil {
		return api.Machine{}, err
	}
	defer host.Close()
	if err := host.Check(ctx); err != nil {
		return api.Machine{}, connectProblem(err)
	}
	if capacity, err := host.Capacity(ctx); err == nil {
		record.CPUs, record.MemoryMB = capacity.CPUs, capacity.MemoryMB
	}
	if err := service.options.Store.CreateMachine(ctx, record); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return api.Machine{}, problem.New("Another machine already has that name.")
		}
		return api.Machine{}, err
	}
	service.publishChanged()
	return machineToAPI(record, computer.Capacity{}), nil
}

func (service *Service) host(ctx context.Context, record store.Machine) (*computer.Host, error) {
	if record.Kind == string(api.MachineLocal) {
		if service.options.LocalOff {
			return nil, errLocalOff
		}
		return computer.NewHost(nil, service.options.LocalCommand), nil
	}
	if record.Kind == string(api.MachineCloud) {
		return nil, errNoSharedHost
	}
	target, err := service.sshTarget(record)
	if err != nil {
		return nil, err
	}
	return computer.NewHost(&target, record.Runtime), nil
}

func connectProblem(err error) error {
	if message, known := problem.Message(err); known {
		return problem.New(message)
	}
	return problem.New(fmt.Sprintf("miko could not use this machine: %v", err))
}

func (service *Service) newMachine(request api.CreateMachineRequest) (store.Machine, error) {
	name, err := checkName(request.Name, "machine")
	if err != nil {
		return store.Machine{}, err
	}
	host, port, err := checkAddress(request.Host, request.Port)
	if err != nil {
		return store.Machine{}, err
	}
	user := strings.TrimSpace(request.User)
	if user == "" || strings.ContainsAny(user, " \t@") {
		return store.Machine{}, problem.New("Give the user name miko signs in as.")
	}
	if request.Runtime != "docker" && request.Runtime != "podman" {
		return store.Machine{}, problem.New("Pick Docker or Podman.")
	}
	if fingerprint(request.HostKey) == "" {
		return store.Machine{}, problem.New("Check the machine's fingerprint first.")
	}
	now := service.options.Now()
	return store.Machine{
		ID: newID(), Name: name, Kind: string(api.MachineSSH), Host: host, Port: port, Username: user,
		HostKey: strings.TrimSpace(request.HostKey), Runtime: request.Runtime, CreatedAt: now, UpdatedAt: now,
	}, nil
}

func checkName(name string, thing string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > maxName {
		return "", problem.New(fmt.Sprintf("Give the %s a name under 60 characters.", thing))
	}
	return name, nil
}

func checkAddress(host string, port int) (string, int, error) {
	host = strings.TrimSpace(host)
	if host == "" || strings.ContainsAny(host, " \t/@") {
		return "", 0, problem.New("Give the machine's host name or IP address.")
	}
	if port == 0 {
		port = defaultSSHPort
	}
	if port < 1 || port > 65535 {
		return "", 0, problem.New("The SSH port must be between 1 and 65535.")
	}
	return host, port, nil
}

func (service *Service) DeleteMachine(ctx context.Context, machineID string) error {
	if machineID == store.LocalMachineID || machineID == store.CloudMachineID {
		return problem.New("This machine can't be removed.")
	}
	computers, err := service.options.Store.ComputersOnMachine(ctx, machineID)
	if err != nil {
		return err
	}
	if len(computers) > 0 {
		return problem.New("Delete this machine's computers first.")
	}
	if err := service.options.Store.DeleteMachine(ctx, machineID); err != nil {
		return err
	}
	service.publishChanged()
	return nil
}

func (service *Service) CheckMachine(ctx context.Context, machineID string) (api.MachineCheck, error) {
	record, err := service.options.Store.Machine(ctx, machineID)
	if err != nil {
		return api.MachineCheck{}, err
	}
	if record.Kind == string(api.MachineCloud) {
		return api.MachineCheck{Online: service.cloudOn()}, nil
	}
	host, err := service.host(ctx, record)
	if err != nil {
		return api.MachineCheck{Online: false, Message: describe(err)}, nil
	}
	defer host.Close()
	if err := host.Check(ctx); err != nil {
		return api.MachineCheck{Online: false, Message: describe(err)}, nil
	}
	if capacity, err := host.Capacity(ctx); err == nil && (capacity.CPUs != record.CPUs || capacity.MemoryMB != record.MemoryMB) {
		service.options.Store.SaveMachineCapacity(ctx, record.ID, capacity.CPUs, capacity.MemoryMB)
		service.publishChanged()
	}
	return api.MachineCheck{Online: true}, nil
}

func (service *Service) RemoveUnusedImages(ctx context.Context, machineID string) (int, error) {
	record, err := service.options.Store.Machine(ctx, machineID)
	if err != nil {
		return 0, err
	}
	host, err := service.host(ctx, record)
	if err != nil {
		return 0, err
	}
	defer host.Close()
	return host.RemoveUnusedImages(ctx, service.options.Image)
}

func (service *Service) CheckLocal(ctx context.Context) api.MachineCheck {
	if service.options.LocalOff {
		return api.MachineCheck{Online: false}
	}
	check, err := service.CheckMachine(ctx, store.LocalMachineID)
	if err != nil {
		return api.MachineCheck{Online: false, Message: describe(err)}
	}
	return check
}

func (service *Service) OtherMachines(ctx context.Context) int {
	records, err := service.options.Store.Machines(ctx)
	if err != nil {
		return 0
	}
	count := 0
	for _, record := range records {
		if record.Kind != string(api.MachineLocal) && !service.machineOff(record) {
			count++
		}
	}
	return count
}

func (service *Service) prepareImages(ctx context.Context) {
	records, err := service.options.Store.Computers(ctx)
	if err != nil {
		return
	}
	pulled := map[string]bool{}
	for _, record := range records {
		if record.Standalone() || record.PC() || record.Released() || onCloud(record) || pulled[record.MachineID] {
			continue
		}
		pulled[record.MachineID] = true
		opened, err := service.computer(ctx, record.ID)
		if err != nil {
			continue
		}
		opened.PullImage(ctx)
	}
}

func newID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
