package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var (
	ErrInvalidBranchName = errors.New("invalid branch name")
	ErrBranchExists      = errors.New("branch already exists")
	ErrNoCommits         = errors.New("repository has no commits")
	ErrNotRepository     = errors.New("folder is not a git repository")
)

const commandTimeout = 60 * time.Second

type CommandError struct {
	Arguments []string
	Output    string
	Err       error
}

func (commandError *CommandError) Error() string {
	return fmt.Sprintf("git %s: %v: %s", strings.Join(commandError.Arguments, " "), commandError.Err, strings.TrimSpace(commandError.Output))
}

func (commandError *CommandError) Unwrap() error {
	return commandError.Err
}

func run(ctx context.Context, directory string, arguments ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, "git", arguments...)
	command.Dir = directory
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	var output bytes.Buffer
	command.Stdout = &output
	command.Stderr = &output
	if err := command.Run(); err != nil {
		return output.String(), &CommandError{Arguments: arguments, Output: output.String(), Err: err}
	}
	return strings.TrimSpace(output.String()), nil
}

func IsRepository(ctx context.Context, directory string) bool {
	output, err := run(ctx, directory, "rev-parse", "--is-inside-work-tree")
	return err == nil && output == "true"
}

func RepositoryRoot(ctx context.Context, directory string) (string, error) {
	output, err := run(ctx, directory, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", ErrNotRepository
	}
	return filepath.Clean(output), nil
}

func HasCommits(ctx context.Context, directory string) bool {
	_, err := run(ctx, directory, "rev-parse", "--verify", "--quiet", "HEAD")
	return err == nil
}

func CurrentBranch(ctx context.Context, directory string) (string, error) {
	output, err := run(ctx, directory, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return "", fmt.Errorf("read current branch: %w", err)
	}
	return output, nil
}

func ValidateBranchName(ctx context.Context, directory string, name string) error {
	if strings.TrimSpace(name) != name || name == "" {
		return ErrInvalidBranchName
	}
	if _, err := run(ctx, directory, "check-ref-format", "--branch", name); err != nil {
		return ErrInvalidBranchName
	}
	return nil
}

func BranchExists(ctx context.Context, directory string, name string) bool {
	_, err := run(ctx, directory, "rev-parse", "--verify", "--quiet", "refs/heads/"+name)
	return err == nil
}

func RefExists(ctx context.Context, directory string, ref string) bool {
	_, err := run(ctx, directory, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	return err == nil
}

func AddWorktree(ctx context.Context, repository string, path string, branch string, base string) error {
	if err := ValidateBranchName(ctx, repository, branch); err != nil {
		return err
	}
	if BranchExists(ctx, repository, branch) {
		return ErrBranchExists
	}
	if !HasCommits(ctx, repository) {
		return ErrNoCommits
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create worktree parent: %w", err)
	}
	if _, err := run(ctx, repository, "worktree", "add", "-b", branch, "--", path, base); err != nil {
		return fmt.Errorf("add worktree: %w", err)
	}
	if _, err := run(ctx, repository, "config", "branch."+branch+".miko-base", base); err != nil {
		return fmt.Errorf("record base branch: %w", err)
	}
	return nil
}

func Initialize(ctx context.Context, directory string) error {
	if _, err := run(ctx, directory, "init"); err != nil {
		return fmt.Errorf("initialize repository: %w", err)
	}
	return nil
}

func CommitEverything(ctx context.Context, directory string, message string) error {
	if _, err := run(ctx, directory, "add", "--all"); err != nil {
		return fmt.Errorf("stage files: %w", err)
	}
	if _, err := run(ctx, directory, "commit", "--allow-empty", "--message", message); err != nil {
		return fmt.Errorf("create commit: %w", err)
	}
	return nil
}

func ListFiles(ctx context.Context, directory string) ([]string, error) {
	output, err := run(ctx, directory, "ls-files", "--cached", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	var paths []string
	seen := map[string]bool{}
	for _, path := range strings.Split(output, "\x00") {
		if path != "" && !seen[path] {
			seen[path] = true
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	return paths, nil
}
