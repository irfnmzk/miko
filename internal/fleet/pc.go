package fleet

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/cdp"
	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	pcImagePrefix   = "pc-"
	maxPCNameLength = 40
	pcConnectLimit  = 30 * time.Second
)

var pcFolderName = regexp.MustCompile(`[^a-z0-9.-]+`)

var (
	errPCHasNoLimits = problem.New("A PC has no limits to change.")
	errPCNotHere     = fmt.Errorf("%w: %w", computer.ErrOffline, problem.New("This PC is reachable only while miko runs in the desktop app on it."))
)

func (service *Service) pcOptions(record store.Computer) (computer.Options, error) {
	if record.ID == store.ThisPCID {
		if !service.options.ThisPC {
			return computer.Options{}, errPCNotHere
		}
		return computer.Options{PC: true, PCRoot: service.options.PCRoot, PCBase: service.options.PCBase, HostRoot: service.options.HostRoot, Now: service.options.Now}, nil
	}
	options, err := service.standaloneOptions(record)
	if err != nil {
		return computer.Options{}, err
	}
	options.Standalone = false
	options.PC = true
	options.PCSystem, options.PCShell = pcSystemOf(record)
	options.PCRoot = computer.PCDataFolder(service.workspaceFolder())
	return options, nil
}

func (service *Service) pcStatus(record store.Computer) api.ComputerStatus {
	if record.ID == store.ThisPCID {
		if service.options.ThisPC {
			return api.ComputerOnline
		}
		return api.ComputerOffline
	}
	if record.HostKey == "" {
		return api.ComputerWaiting
	}
	if service.isConnected(record.ID) {
		return api.ComputerOnline
	}
	return api.ComputerOffline
}

func pcSystem(record store.Computer) string {
	if record.ID == store.ThisPCID {
		return runtime.GOOS
	}
	system, _ := pcSystemOf(record)
	return system
}

func pcSystemOf(record store.Computer) (string, string) {
	reported, found := strings.CutPrefix(record.AgentImage, pcImagePrefix)
	if !found || reported == "" {
		return "linux", ""
	}
	system, shell, _ := strings.Cut(reported, "-")
	return system, shell
}

func (service *Service) workspaceFolder() string {
	parsed, err := url.Parse(service.options.PublicURL)
	if err != nil || parsed.Hostname() == "" {
		return "remote"
	}
	return pcFolderName.ReplaceAllString(strings.ToLower(parsed.Hostname()), "-")
}

func (service *Service) hidden(record store.Computer, hiddenMachines map[string]bool) bool {
	if record.ID == store.ThisPCID {
		return !service.options.ThisPC
	}
	return hiddenMachines[record.MachineID]
}

func (service *Service) ownerOf(ctx context.Context, record store.Computer) string {
	if !record.PC() || record.OwnerID != "" {
		return record.OwnerID
	}
	owner, err := service.options.Store.WorkspaceOwner(ctx)
	if err != nil {
		return ""
	}
	return owner.ID
}

func describePC(record store.Computer) string {
	system, shell := runtime.GOOS, computer.LocalShell()
	if record.ID != store.ThisPCID {
		system, shell = pcSystemOf(record)
	}
	return fmt.Sprintf("%s, the user's own %s computer with no container. Commands run as the user in %s, with no limits.%s Risky commands (installs, deleting outside your home, git push, admin rights, system settings) show the user their own approval card when you run them: just run the command, and never also ask with request_approval. The browser command drives a hidden Chrome with miko's own profile on this PC; never open Chrome or the default browser yourself, that opens the user's own windows; the user watches it in miko, and request_takeover lets them take over for captchas and sign-ins, which stay. Your commands already run on this PC: use your usual command tool. computer_observe and computer_act see only that hidden browser's page, never a desktop or terminal.", record.Name, systemName(system), ShellName(system, shell), windowsGuidance(system))
}

func (service *Service) describePCWithHome(ctx context.Context, record store.Computer) string {
	description := describePC(record)
	opened, err := service.computer(ctx, record.ID)
	if err != nil {
		return description
	}
	home, err := opened.UserHomeOnPC(ctx)
	if err != nil || home == "" {
		return description
	}
	return description + fmt.Sprintf(" The user's own home folder is %s; when they say \"my home folder\" or \"my files\" they mean that, not your home.", home)
}

func systemName(system string) string {
	switch system {
	case "windows":
		return "Windows"
	case "darwin":
		return "macOS"
	}
	return "Linux"
}

func ShellName(system string, shell string) string {
	if system != "windows" {
		return "bash"
	}
	if shell == computer.PowerShellSeven {
		return "PowerShell 7"
	}
	return "Windows PowerShell 5.1"
}

func windowsGuidance(system string) string {
	if system != "windows" {
		return ""
	}
	return " Write PowerShell, not bash: Windows paths, Get-ChildItem and Get-Content, Start-Process -WindowStyle Hidden -RedirectStandardOutput <file> for something that must keep running (like a sign-in that waits), winget to install software, and git and gh as usual."
}

func (service *Service) OnPC(ctx context.Context, botID string) bool {
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil || computerID == "" {
		return false
	}
	record, err := service.options.Store.Computer(ctx, computerID)
	return err == nil && record.PC()
}

func (service *Service) PCHome(ctx context.Context, botID string) (string, bool) {
	computerID, err := service.options.Store.BotComputer(ctx, botID)
	if err != nil || computerID == "" {
		return "", false
	}
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil || !record.PC() {
		return "", false
	}
	opened, err := service.computer(ctx, computerID)
	if err != nil {
		return "", true
	}
	if err := service.ensurePCFolder(ctx, botID, computerID, opened); err != nil {
		return "", true
	}
	home, err := opened.BotHomeOnPC(ctx, botID)
	if err != nil {
		return "", true
	}
	return home, true
}

func (service *Service) PathOnPC(ctx context.Context, botID string, hostPath string) (string, bool) {
	home, onPC := service.PCHome(ctx, botID)
	if !onPC || home == "" {
		return "", false
	}
	path := hostPath
	if unescaped, err := url.PathUnescape(hostPath); err == nil {
		path = unescaped
	}
	if windowsPath, found := computer.WindowsPathInside(path); found {
		return windowsPath, true
	}
	relative, err := filepath.Rel(filepath.Join(service.options.HostRoot, botID, "home"), path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, "../") {
		return "", false
	}
	return computer.JoinOnPC(home, filepath.ToSlash(relative)), true
}

func (service *Service) RegisterPC(ctx context.Context, name string) (api.PCJoin, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxPCNameLength {
		return api.PCJoin{}, problem.New("Name this PC in 1 to 40 characters.")
	}
	name, err := service.freeComputerName(ctx, name)
	if err != nil {
		return api.PCJoin{}, err
	}
	now := service.options.Now()
	record := store.Computer{ID: newID(), OwnerID: member.CurrentID(ctx), Name: name, Kind: store.ComputerKindPC, CreatedAt: now, UpdatedAt: now}
	token, err := randomToken()
	if err != nil {
		return api.PCJoin{}, err
	}
	record.JoinHash = hashToken(token)
	record.JoinExpiresAt = now.Add(joinLifetime)
	if err := service.options.Store.CreateComputer(ctx, record); err != nil {
		return api.PCJoin{}, err
	}
	service.publishChanged()
	summary, err := service.summary(ctx, record)
	if err != nil {
		return api.PCJoin{}, err
	}
	return api.PCJoin{Computer: summary, JoinToken: token}, nil
}

func (service *Service) RenamePC(ctx context.Context, computerID string, name string) (api.Computer, error) {
	record, err := service.ownComputer(ctx, computerID)
	if err != nil {
		return api.Computer{}, err
	}
	if !record.PC() {
		return api.Computer{}, problem.New("Only PCs can be renamed.")
	}
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxPCNameLength {
		return api.Computer{}, problem.New("Name this PC in 1 to 40 characters.")
	}
	if name == record.Name {
		return service.summary(ctx, record)
	}
	if err := service.checkPCName(ctx, record.ID, name); err != nil {
		return api.Computer{}, err
	}
	record.Name = name
	record.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateComputer(ctx, record); err != nil {
		return api.Computer{}, err
	}
	service.publishChanged()
	return service.summary(ctx, record)
}

func (service *Service) checkPCName(ctx context.Context, computerID string, name string) error {
	existing, err := service.options.Store.ComputerByName(ctx, name)
	if errors.Is(err, store.ErrNotFound) || existing.ID == computerID {
		return nil
	}
	if err != nil {
		return err
	}
	return problem.New(fmt.Sprintf("A computer named %s already exists.", name))
}

func (service *Service) freeComputerName(ctx context.Context, name string) (string, error) {
	candidate := name
	for number := 2; number < 100; number++ {
		if _, err := service.options.Store.ComputerByName(ctx, candidate); errors.Is(err, store.ErrNotFound) {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s %d", name, number)
	}
	return "", problem.New("Pick another name for this PC.")
}

func (service *Service) holdPCConnection(computerID string) {
	record, err := service.options.Store.Computer(service.watching, computerID)
	if err != nil || !record.PC() {
		return
	}
	opened, err := service.computer(service.watching, computerID)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(service.watching, pcConnectLimit)
	defer cancel()
	opened.Ensure(ctx)
}

func (service *Service) pcComputerOfBot(ctx context.Context, botID string) (*computer.Computer, error) {
	if !service.OnPC(ctx, botID) {
		return nil, problem.New("This bot's computer isn't a PC.")
	}
	return service.workingComputer(ctx, botID)
}

func (service *Service) OpenPCBrowser(ctx context.Context, botID string) (*cdp.Conn, bool, error) {
	opened, err := service.pcComputerOfBot(ctx, botID)
	if err != nil {
		return nil, false, err
	}
	browser, err := opened.OpenPCBrowser(ctx)
	if err != nil {
		return nil, false, err
	}
	return browser, opened.PCBrowserShown(ctx), nil
}

func (service *Service) StartPCBrowser(ctx context.Context, botID string) error {
	opened, err := service.pcComputerOfBot(ctx, botID)
	if err != nil {
		return err
	}
	return opened.StartPCBrowser(ctx, botID)
}

func (service *Service) ShowPCBrowser(ctx context.Context, botID string, shown bool) error {
	opened, err := service.pcComputerOfBot(ctx, botID)
	if err != nil {
		return err
	}
	return opened.ShowPCBrowser(ctx, botID, shown)
}
