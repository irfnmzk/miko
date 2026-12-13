package session

import (
	"context"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/git"
	"github.com/irfnmzk/miko/internal/problem"
)

func (service *Service) Diff(ctx context.Context, sessionID string, scope api.DiffScope) (api.SessionDiff, error) {
	if scope != api.DiffUncommitted && scope != api.DiffBranch {
		return api.SessionDiff{}, problem.New("Unknown diff scope. Use uncommitted or branch.")
	}
	record, err := service.options.Store.Session(ctx, sessionID)
	if err != nil {
		return api.SessionDiff{}, err
	}
	result := api.SessionDiff{Scope: scope}
	if !git.IsRepository(ctx, record.Cwd) {
		return result, nil
	}
	result.IsRepository = true
	patch, err := service.patchFor(ctx, record.Cwd, record.BaseBranch, scope)
	if err != nil {
		return api.SessionDiff{}, err
	}
	result.BaseRef = patch.BaseRef
	result.Patch = patch.Text
	result.Truncated = patch.Truncated
	return result, nil
}

func (service *Service) patchFor(ctx context.Context, cwd string, baseBranch string, scope api.DiffScope) (git.Patch, error) {
	if scope == api.DiffUncommitted {
		return git.UncommittedChanges(ctx, cwd)
	}
	if baseBranch == "" {
		baseBranch = git.DefaultBranch(ctx, cwd)
	}
	if baseBranch == "" {
		return git.UncommittedChanges(ctx, cwd)
	}
	return git.BranchChanges(ctx, cwd, baseBranch)
}
