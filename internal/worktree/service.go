package worktree

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

const signInHint = "The repository needs a sign-in, or does not exist. Sign in to GitHub first (gh auth login, or use_secret with a GH_TOKEN from your vault), then call open_worktree again."

var signInSigns = []string{"could not read Username", "Authentication failed", "Repository not found", "terminal prompts disabled"}

const (
	MainChat    = "main"
	branchStart = "miko/"
	storeFolder = "repos"
	treeFolder  = "worktrees"
)

type Runner func(ctx context.Context, botID string, line string, windowsLine string) (string, error)

type Options struct {
	Store *store.Store
	Run   Runner
	Home  func(botID string) string
	Now   func() time.Time
}

type Service struct {
	options Options
	mutex   sync.Mutex
	busy    map[string]*sync.Mutex
}

type Closed struct {
	Worktree      store.Worktree
	BranchDeleted bool
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{options: options, busy: map[string]*sync.Mutex{}}
}

func (service *Service) Open(ctx context.Context, botID string, owner string, repo string, slug string) (store.Worktree, bool, error) {
	source, name, err := ParseRepo(repo)
	if err != nil {
		return store.Worktree{}, false, err
	}
	unlock := service.lockBot(botID)
	defer unlock()
	if existing, err := service.options.Store.Worktree(ctx, botID, owner, name); err == nil {
		return service.withFullPath(existing), false, nil
	}
	branch, err := branchOf(slug)
	if err != nil {
		return store.Worktree{}, false, err
	}
	target := treeFolder + "/" + owner + "/" + name
	output, err := service.options.Run(ctx, botID, openLine(source, storeOf(name), target, branch), openWindowsLine(source, storeOf(name), target, branch))
	if err != nil {
		return store.Worktree{}, false, commandError("open the worktree", output, err)
	}
	worktree := store.Worktree{
		BotID:     botID,
		Owner:     owner,
		Repo:      name,
		Source:    source,
		Branch:    branch,
		Base:      lastLine(output),
		Path:      target,
		CreatedAt: service.options.Now(),
	}
	if err := service.options.Store.CreateWorktree(ctx, worktree); err != nil {
		return store.Worktree{}, false, err
	}
	return service.withFullPath(worktree), true, nil
}

func (service *Service) Close(ctx context.Context, botID string, owner string, repo string) (Closed, error) {
	name, err := nameToClose(repo)
	if err != nil {
		return Closed{}, err
	}
	unlock := service.lockBot(botID)
	defer unlock()
	worktree, err := service.options.Store.Worktree(ctx, botID, owner, name)
	if errors.Is(err, store.ErrNotFound) {
		return Closed{}, fmt.Errorf("no worktree of %s is open here", name)
	}
	if err != nil {
		return Closed{}, err
	}
	return service.close(ctx, worktree)
}

func (service *Service) CloseAll(ctx context.Context, botID string, owner string) ([]Closed, error) {
	unlock := service.lockBot(botID)
	defer unlock()
	worktrees, err := service.options.Store.WorktreesOf(ctx, botID, owner)
	if err != nil {
		return nil, err
	}
	closed := []Closed{}
	for _, worktree := range worktrees {
		result, err := service.close(ctx, worktree)
		if err != nil {
			return closed, err
		}
		closed = append(closed, result)
	}
	return closed, nil
}

func (service *Service) Of(ctx context.Context, botID string, owner string) []store.Worktree {
	worktrees, err := service.options.Store.WorktreesOf(ctx, botID, owner)
	if err != nil {
		return nil
	}
	for index := range worktrees {
		worktrees[index] = service.withFullPath(worktrees[index])
	}
	return worktrees
}

func (service *Service) close(ctx context.Context, worktree store.Worktree) (Closed, error) {
	repository, target := storeOf(worktree.Repo), worktree.Path
	output, err := service.options.Run(ctx, worktree.BotID, closeLine(repository, target, worktree.Branch), closeWindowsLine(repository, target, worktree.Branch))
	if err != nil {
		return Closed{}, commandError("close the worktree of "+worktree.Repo, output, err)
	}
	if err := service.options.Store.DeleteWorktree(ctx, worktree.BotID, worktree.Owner, worktree.Repo); err != nil {
		return Closed{}, err
	}
	return Closed{Worktree: service.withFullPath(worktree), BranchDeleted: lastLine(output) == "deleted"}, nil
}

func (service *Service) lockBot(botID string) func() {
	service.mutex.Lock()
	lock, found := service.busy[botID]
	if !found {
		lock = &sync.Mutex{}
		service.busy[botID] = lock
	}
	service.mutex.Unlock()
	lock.Lock()
	return lock.Unlock
}

func (service *Service) withFullPath(worktree store.Worktree) store.Worktree {
	worktree.Path = inHome(service.options.Home(worktree.BotID), worktree.Path)
	return worktree
}

func inHome(home string, relative string) string {
	if strings.Contains(home, `\`) {
		return strings.TrimRight(home, `\`) + `\` + strings.ReplaceAll(relative, "/", `\`)
	}
	return strings.TrimRight(home, "/") + "/" + relative
}

func storeOf(name string) string {
	return storeFolder + "/" + name + ".git"
}

func lastLine(output string) string {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func commandError(action string, output string, err error) error {
	output = strings.TrimSpace(output)
	if output == "" {
		return fmt.Errorf("%s: %w", action, err)
	}
	if needsSignIn(output) {
		return fmt.Errorf("%s: %s\n%s", action, output, signInHint)
	}
	return fmt.Errorf("%s: %s", action, output)
}

func needsSignIn(output string) bool {
	for _, sign := range signInSigns {
		if strings.Contains(output, sign) {
			return true
		}
	}
	return false
}
