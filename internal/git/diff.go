package git

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
)

const (
	emptyTree     = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"
	maxPatchBytes = 4 << 20
)

type Patch struct {
	BaseRef   string
	Text      string
	Truncated bool
}

func DefaultBranch(ctx context.Context, directory string) string {
	if remoteHead, err := run(ctx, directory, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); err == nil {
		return strings.TrimPrefix(remoteHead, "origin/")
	}
	for _, candidate := range []string{"main", "master"} {
		if BranchExists(ctx, directory, candidate) {
			return candidate
		}
	}
	return ""
}

func UncommittedChanges(ctx context.Context, directory string) (Patch, error) {
	base := "HEAD"
	if !HasCommits(ctx, directory) {
		base = emptyTree
	}
	return changesSince(ctx, directory, base, "HEAD")
}

func BranchChanges(ctx context.Context, directory string, baseBranch string) (Patch, error) {
	if !HasCommits(ctx, directory) {
		return UncommittedChanges(ctx, directory)
	}
	mergeBase, err := run(ctx, directory, "merge-base", "HEAD", baseBranch)
	if err != nil {
		return Patch{}, err
	}
	return changesSince(ctx, directory, mergeBase, baseBranch)
}

func changesSince(ctx context.Context, directory string, base string, baseRef string) (Patch, error) {
	var patch bytes.Buffer
	tracked, err := diffOutput(ctx, directory, "diff", "--no-color", "--no-ext-diff", "--src-prefix=a/", "--dst-prefix=b/", "--find-renames", base)
	if err != nil {
		return Patch{}, err
	}
	patch.Write(tracked)
	untracked, err := run(ctx, directory, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return Patch{}, err
	}
	for _, path := range strings.Split(untracked, "\x00") {
		if path == "" || patch.Len() > maxPatchBytes {
			continue
		}
		added, err := diffOutput(ctx, directory, "diff", "--no-color", "--no-ext-diff", "--src-prefix=a/", "--dst-prefix=b/", "--no-index", "--", os.DevNull, path)
		if err != nil {
			return Patch{}, err
		}
		patch.Write(added)
	}
	result := Patch{BaseRef: baseRef, Text: patch.String()}
	if patch.Len() > maxPatchBytes {
		result.Text = cutAtFileBoundary(result.Text, maxPatchBytes)
		result.Truncated = true
	}
	return result, nil
}

func diffOutput(ctx context.Context, directory string, arguments ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, "git", arguments...)
	command.Dir = directory
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	var output, errorOutput bytes.Buffer
	command.Stdout = &output
	command.Stderr = &errorOutput
	err := command.Run()
	var exitError *exec.ExitError
	if errors.As(err, &exitError) && exitError.ExitCode() == 1 {
		return output.Bytes(), nil
	}
	if err != nil {
		return nil, &CommandError{Arguments: arguments, Output: errorOutput.String(), Err: err}
	}
	return output.Bytes(), nil
}

func cutAtFileBoundary(patch string, limit int) string {
	cut := strings.LastIndex(patch[:limit], "\ndiff --git ")
	if cut <= 0 {
		return ""
	}
	return patch[:cut+1]
}
