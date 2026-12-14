package session

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/git"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	LocationScratch  = "scratch"
	LocationFolder   = "folder"
	LocationWorktree = "worktree"
	LocationBot      = "bot"
	LocationGroup    = "group"
)

func (service *Service) CreateSession(ctx context.Context, request api.CreateSessionRequest) (api.Session, error) {
	harnessID, err := service.validHarness(request.Harness)
	if err != nil {
		return api.Session{}, err
	}
	record, err := service.prepareLocation(ctx, request)
	if err != nil {
		return api.Session{}, err
	}
	record.Harness = harnessID
	record.Model = request.Model
	record.ModelOptions = encodeOptions(request.ModelOptions)
	now := service.options.Now()
	record.CreatedAt = now
	record.UpdatedAt = now
	if err := service.options.Store.CreateSession(ctx, record); err != nil {
		return api.Session{}, err
	}
	created := service.toAPISession(record)
	service.options.Publisher.Publish(api.Event{Type: api.EventSessionChanged, SessionID: record.ID, Session: &created})
	return created, nil
}

func (service *Service) prepareLocation(ctx context.Context, request api.CreateSessionRequest) (store.Session, error) {
	switch request.Location {
	case LocationScratch, "":
		return service.prepareScratch()
	case LocationFolder:
		return service.prepareFolder(ctx, request.ProjectID)
	case LocationWorktree:
		return service.prepareWorktree(ctx, request)
	default:
		return store.Session{}, problem.New("Unknown session location " + request.Location + ".")
	}
}

func (service *Service) prepareScratch() (store.Session, error) {
	id := newID()
	cwd := filepath.Join(service.options.ScratchRoot, id)
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		return store.Session{}, fmt.Errorf("create scratch folder: %w", err)
	}
	return store.Session{ID: id, Location: LocationScratch, Cwd: cwd}, nil
}

func (service *Service) prepareFolder(ctx context.Context, projectID string) (store.Session, error) {
	project, err := service.requireProject(ctx, projectID)
	if err != nil {
		return store.Session{}, err
	}
	return store.Session{ID: newID(), Location: LocationFolder, Cwd: project.Path, ProjectID: project.ID}, nil
}

func (service *Service) prepareWorktree(ctx context.Context, request api.CreateSessionRequest) (store.Session, error) {
	project, err := service.requireProject(ctx, request.ProjectID)
	if err != nil {
		return store.Session{}, err
	}
	if !git.IsRepository(ctx, project.Path) {
		return store.Session{}, problem.New("Worktrees need a git repository. Initialize git for this project first.")
	}
	base, err := chooseBase(ctx, project.Path, request.BaseBranch)
	if err != nil {
		return store.Session{}, err
	}
	branch := strings.TrimSpace(request.Branch)
	path := filepath.Join(service.options.WorktreesRoot, project.Name, strings.ReplaceAll(branch, "/", "-"))
	if _, err := os.Stat(path); err == nil {
		return store.Session{}, problem.New("A worktree folder for this branch already exists at " + path + ".")
	}
	if err := git.AddWorktree(ctx, project.Path, path, branch, base); err != nil {
		return store.Session{}, worktreeProblem(err, branch)
	}
	return store.Session{
		ID:         newID(),
		Location:   LocationWorktree,
		Cwd:        path,
		ProjectID:  project.ID,
		Branch:     branch,
		BaseBranch: base,
	}, nil
}

func (service *Service) requireProject(ctx context.Context, projectID string) (store.Project, error) {
	if projectID == "" {
		return store.Project{}, problem.New("Choose a project for this session.")
	}
	project, err := service.options.Store.Project(ctx, projectID)
	if errors.Is(err, store.ErrNotFound) {
		return store.Project{}, problem.New("That project no longer exists.")
	}
	return project, err
}

func chooseBase(ctx context.Context, repository string, requested string) (string, error) {
	base := strings.TrimSpace(requested)
	if base == "" {
		current, err := git.CurrentBranch(ctx, repository)
		if err != nil {
			return "", problem.New("The project folder has no branch checked out. Type a base branch.")
		}
		base = current
	}
	if !git.RefExists(ctx, repository, base) {
		return "", problem.New("Base branch " + base + " does not exist.")
	}
	return base, nil
}

func worktreeProblem(err error, branch string) error {
	switch {
	case errors.Is(err, git.ErrInvalidBranchName):
		return problem.New("\"" + branch + "\" is not a valid branch name.")
	case errors.Is(err, git.ErrBranchExists):
		return problem.New("Branch " + branch + " already exists. Pick another name.")
	case errors.Is(err, git.ErrNoCommits):
		return problem.New("This repository has no commits yet. Create the first commit, then try again.")
	default:
		return err
	}
}

func (service *Service) CreateBotChat(ctx context.Context, cwd string, title string, selection api.SelectionRequest) (store.Session, error) {
	harnessID, err := service.validHarness(selection.Harness)
	if err != nil {
		return store.Session{}, err
	}
	now := service.options.Now()
	record := store.Session{
		ID:           newID(),
		Title:        title,
		Location:     LocationBot,
		Cwd:          cwd,
		Harness:      harnessID,
		Model:        selection.Model,
		ModelOptions: encodeOptions(selection.ModelOptions),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := service.options.Store.CreateSession(ctx, record); err != nil {
		return store.Session{}, err
	}
	return record, nil
}

func (service *Service) CreateGroupChat(ctx context.Context, cwd string, title string) (store.Session, error) {
	now := service.options.Now()
	record := store.Session{ID: newID(), Title: title, Location: LocationGroup, Cwd: cwd, CreatedAt: now, UpdatedAt: now}
	if err := service.options.Store.CreateSession(ctx, record); err != nil {
		return store.Session{}, err
	}
	return record, nil
}

func (service *Service) CreateRunSession(ctx context.Context, chat store.Session, title string) (store.Session, error) {
	now := service.options.Now()
	record := store.Session{
		ID:           newID(),
		Title:        title,
		Location:     LocationBot,
		Cwd:          chat.Cwd,
		Harness:      chat.Harness,
		Model:        chat.Model,
		ModelOptions: chat.ModelOptions,
		BotID:        chat.BotID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := service.options.Store.CreateSession(ctx, record); err != nil {
		return store.Session{}, err
	}
	return record, nil
}
