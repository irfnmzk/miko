package project

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/git"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const folderLimit = 300

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store     *store.Store
	Publisher Publisher
	Home      string
	Now       func() time.Time
}

type Service struct {
	options Options
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{options: options}
}

func (service *Service) Projects(ctx context.Context) ([]api.Project, error) {
	records, err := service.options.Store.Projects(ctx)
	if err != nil {
		return nil, err
	}
	projects := make([]api.Project, 0, len(records))
	for _, record := range records {
		projects = append(projects, service.describe(ctx, record))
	}
	return projects, nil
}

func (service *Service) Project(ctx context.Context, id string) (api.Project, error) {
	record, err := service.options.Store.Project(ctx, id)
	if err != nil {
		return api.Project{}, err
	}
	return service.describe(ctx, record), nil
}

func (service *Service) Add(ctx context.Context, rawPath string) (api.Project, error) {
	path, err := service.resolveFolder(rawPath)
	if err != nil {
		return api.Project{}, err
	}
	if root, err := git.RepositoryRoot(ctx, path); err == nil && root != path {
		return api.Project{}, problem.New("This folder is inside the repository at " + root + ". Add that folder instead.")
	}
	record := store.Project{ID: newID(), Name: filepath.Base(path), Path: path, CreatedAt: service.options.Now()}
	err = service.options.Store.CreateProject(ctx, record)
	if errors.Is(err, store.ErrDuplicate) {
		return api.Project{}, problem.New("This folder is already a project.")
	}
	if err != nil {
		return api.Project{}, err
	}
	return service.publish(ctx, record), nil
}

func (service *Service) Remove(ctx context.Context, id string) error {
	if err := service.options.Store.DeleteProject(ctx, id); err != nil {
		return err
	}
	service.options.Publisher.Publish(api.Event{Type: api.EventProjectRemoved, ProjectID: id})
	return nil
}

func (service *Service) InitializeGit(ctx context.Context, id string) (api.Project, error) {
	record, err := service.options.Store.Project(ctx, id)
	if err != nil {
		return api.Project{}, err
	}
	if !git.IsRepository(ctx, record.Path) {
		if err := git.Initialize(ctx, record.Path); err != nil {
			return api.Project{}, err
		}
	}
	if !git.HasCommits(ctx, record.Path) {
		if err := git.CommitEverything(ctx, record.Path, "Initial commit"); err != nil {
			return api.Project{}, problem.New("Could not create the first commit: " + err.Error())
		}
	}
	return service.publish(ctx, record), nil
}

func (service *Service) Folders(ctx context.Context, rawPath string) (api.FolderListing, error) {
	if strings.TrimSpace(rawPath) == "" {
		rawPath = service.options.Home
	}
	path, err := service.resolveFolder(rawPath)
	if err != nil {
		return api.FolderListing{}, err
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return api.FolderListing{}, problem.New("Cannot read " + path + ".")
	}
	listing := api.FolderListing{Path: path, Parent: filepath.Dir(path), Folders: []api.Folder{}}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		child := filepath.Join(path, entry.Name())
		_, gitErr := os.Stat(filepath.Join(child, ".git"))
		listing.Folders = append(listing.Folders, api.Folder{Name: entry.Name(), Path: child, IsRepository: gitErr == nil})
		if len(listing.Folders) == folderLimit {
			break
		}
	}
	sort.Slice(listing.Folders, func(left, right int) bool {
		return strings.ToLower(listing.Folders[left].Name) < strings.ToLower(listing.Folders[right].Name)
	})
	return listing, nil
}

func (service *Service) resolveFolder(rawPath string) (string, error) {
	path := strings.TrimSpace(rawPath)
	if path == "~" || strings.HasPrefix(path, "~/") {
		path = filepath.Join(service.options.Home, strings.TrimPrefix(path, "~"))
	}
	if !filepath.IsAbs(path) {
		return "", problem.New("Use a full path, such as ~/code/app.")
	}
	path = filepath.Clean(path)
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "", problem.New(path + " is not a folder.")
	}
	return path, nil
}

func (service *Service) publish(ctx context.Context, record store.Project) api.Project {
	described := service.describe(ctx, record)
	service.options.Publisher.Publish(api.Event{Type: api.EventProjectChanged, ProjectID: record.ID, Project: &described})
	return described
}

func (service *Service) describe(ctx context.Context, record store.Project) api.Project {
	described := api.Project{
		ID:        record.ID,
		Name:      record.Name,
		Path:      record.Path,
		CreatedAt: record.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	described.SessionCount, _ = service.options.Store.CountProjectSessions(ctx, record.ID)
	described.IsRepository = git.IsRepository(ctx, record.Path)
	if !described.IsRepository {
		return described
	}
	described.HasCommits = git.HasCommits(ctx, record.Path)
	described.CurrentBranch, _ = git.CurrentBranch(ctx, record.Path)
	return described
}

func newID() string {
	bytes := make([]byte, 12)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
