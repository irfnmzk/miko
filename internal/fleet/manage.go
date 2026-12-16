package fleet

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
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
	maxComputerName   = 60
	authorizedKeysTip = `mkdir -p ~/.ssh && chmod 700 ~/.ssh && echo '%s' >> ~/.ssh/authorized_keys && chmod 600 ~/.ssh/authorized_keys`
)

func (service *Service) List(ctx context.Context) ([]api.Computer, error) {
	records, err := service.options.Store.Computers(ctx)
	if err != nil {
		return nil, err
	}
	computers := make([]api.Computer, 0, len(records))
	for _, record := range records {
		if record.ID == store.BuiltInComputerID && !service.BuiltInOn() {
			continue
		}
		botIDs, err := service.options.Store.BotsOnComputer(ctx, record.ID)
		if err != nil {
			return nil, err
		}
		computers = append(computers, toAPI(record, botIDs))
	}
	return computers, nil
}

func toAPI(record store.Computer, botIDs []string) api.Computer {
	return api.Computer{
		ID:          record.ID,
		Name:        record.Name,
		Kind:        api.ComputerKind(record.Kind),
		Host:        record.Host,
		Port:        record.Port,
		User:        record.Username,
		Runtime:     record.Runtime,
		Fingerprint: fingerprint(record.HostKey),
		BotIDs:      botIDs,
		CreatedAt:   record.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (service *Service) Access() (api.ComputerAccess, error) {
	publicKey, err := service.publicKey()
	if err != nil {
		return api.ComputerAccess{}, err
	}
	return api.ComputerAccess{PublicKey: publicKey, Command: fmt.Sprintf(authorizedKeysTip, publicKey)}, nil
}

func (service *Service) Scan(ctx context.Context, request api.ScanComputerRequest) (api.ScanComputerResponse, error) {
	host, port, err := checkAddress(request.Host, request.Port)
	if err != nil {
		return api.ScanComputerResponse{}, err
	}
	signer, err := service.signer()
	if err != nil {
		return api.ScanComputerResponse{}, err
	}
	hostKey, err := computer.FetchHostKey(ctx, computer.SSHTarget{Host: host, Port: port, Signer: signer})
	if err != nil {
		return api.ScanComputerResponse{}, problem.New(fmt.Sprintf("Can't reach %s on port %d: %v", host, port, err))
	}
	return api.ScanComputerResponse{HostKey: hostKey, Fingerprint: fingerprint(hostKey)}, nil
}

func (service *Service) Create(ctx context.Context, request api.CreateComputerRequest) (api.Computer, error) {
	record, err := service.newRecord(request)
	if err != nil {
		return api.Computer{}, err
	}
	options, err := service.computerOptions(record)
	if err != nil {
		return api.Computer{}, err
	}
	candidate := computer.New(options)
	defer candidate.Close()
	if err := candidate.Check(ctx); err != nil {
		return api.Computer{}, connectProblem(err)
	}
	if err := service.options.Store.CreateComputer(ctx, record); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return api.Computer{}, problem.New("Another computer already has that name.")
		}
		return api.Computer{}, err
	}
	adopted := service.adoptStrandedBots(ctx, record.ID)
	service.publishChanged()
	return toAPI(record, adopted), nil
}

func (service *Service) adoptStrandedBots(ctx context.Context, computerID string) []string {
	if service.BuiltInOn() {
		return []string{}
	}
	stranded, err := service.options.Store.BotsOnComputer(ctx, store.BuiltInComputerID)
	if err != nil {
		return []string{}
	}
	adopted := []string{}
	for _, botID := range stranded {
		if err := service.options.Store.SetBotComputer(ctx, botID, computerID); err != nil {
			continue
		}
		adopted = append(adopted, botID)
		service.botChanged(ctx, botID)
	}
	return adopted
}

func connectProblem(err error) error {
	if message, known := problem.Message(err); known {
		return problem.New(message)
	}
	return problem.New(fmt.Sprintf("miko could not use this computer: %v", err))
}

func (service *Service) newRecord(request api.CreateComputerRequest) (store.Computer, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" || len([]rune(name)) > maxComputerName {
		return store.Computer{}, problem.New("Give the computer a name under 60 characters.")
	}
	host, port, err := checkAddress(request.Host, request.Port)
	if err != nil {
		return store.Computer{}, err
	}
	user := strings.TrimSpace(request.User)
	if user == "" || strings.ContainsAny(user, " \t@") {
		return store.Computer{}, problem.New("Give the user name miko signs in as.")
	}
	if request.Runtime != "docker" && request.Runtime != "podman" {
		return store.Computer{}, problem.New("Pick Docker or Podman.")
	}
	if fingerprint(request.HostKey) == "" {
		return store.Computer{}, problem.New("Check the computer's fingerprint first.")
	}
	now := service.options.Now()
	return store.Computer{
		ID: newID(), Name: name, Kind: string(api.ComputerSSH), Host: host, Port: port, Username: user,
		HostKey: strings.TrimSpace(request.HostKey), Runtime: request.Runtime, CreatedAt: now, UpdatedAt: now,
	}, nil
}

func checkAddress(host string, port int) (string, int, error) {
	host = strings.TrimSpace(host)
	if host == "" || strings.ContainsAny(host, " \t/@") {
		return "", 0, problem.New("Give the computer's host name or IP address.")
	}
	if port == 0 {
		port = defaultSSHPort
	}
	if port < 1 || port > 65535 {
		return "", 0, problem.New("The SSH port must be between 1 and 65535.")
	}
	return host, port, nil
}

func (service *Service) Delete(ctx context.Context, computerID string) error {
	if computerID == store.BuiltInComputerID {
		return problem.New("The built-in computer can't be removed.")
	}
	botIDs, err := service.options.Store.BotsOnComputer(ctx, computerID)
	if err != nil {
		return err
	}
	if len(botIDs) > 0 {
		return problem.New("Move this computer's bots to another computer first.")
	}
	if err := service.options.Store.DeleteComputer(ctx, computerID); err != nil {
		return err
	}
	service.forget(computerID)
	service.dropTunnel(computerID)
	service.publishChanged()
	return nil
}

func (service *Service) Check(ctx context.Context, computerID string) (api.ComputerCheck, error) {
	target, err := service.computer(ctx, computerID)
	if errors.Is(err, store.ErrNotFound) {
		return api.ComputerCheck{}, store.ErrNotFound
	}
	if err != nil {
		return api.ComputerCheck{}, err
	}
	if err := target.Check(ctx); err != nil {
		message, known := problem.Message(err)
		if !known {
			message = err.Error()
		}
		return api.ComputerCheck{Online: false, Message: message}, nil
	}
	return api.ComputerCheck{Online: true}, nil
}

func (service *Service) publishChanged() {
	if service.options.Publisher != nil {
		service.options.Publisher.Publish(api.Event{Type: api.EventComputersChanged})
	}
}

func newID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func (service *Service) CheckBuiltIn(ctx context.Context) api.ComputerCheck {
	if !service.BuiltInOn() {
		return api.ComputerCheck{Online: false}
	}
	check, err := service.Check(ctx, store.BuiltInComputerID)
	if err != nil {
		return api.ComputerCheck{Online: false, Message: describe(err)}
	}
	return check
}

func (service *Service) OtherComputers(ctx context.Context) int {
	records, err := service.options.Store.Computers(ctx)
	if err != nil {
		return 0
	}
	count := 0
	for _, record := range records {
		if record.Kind != string(api.ComputerBuiltIn) {
			count++
		}
	}
	return count
}
