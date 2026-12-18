package worktree

import (
	"errors"
	"regexp"
	"strings"
)

const maxSlugLength = 40

var (
	shortRepo     = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	repoName      = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	notSlug       = regexp.MustCompile(`[^a-z0-9]+`)
	errRepo       = errors.New("give the repository as owner/name for GitHub, or as its clone URL")
	errSlug       = errors.New("give a short slug of what the change does, like fix-login-redirect")
	errRemoteRepo = errors.New("give a repository on a server, not a local folder")
)

func ParseRepo(repo string) (string, string, error) {
	repo = strings.TrimSpace(repo)
	if shortRepo.MatchString(repo) && !hasDotPart(repo) {
		return "https://github.com/" + strings.TrimSuffix(repo, ".git") + ".git", nameOf(repo), nil
	}
	if !strings.Contains(repo, "://") && !strings.Contains(repo, "@") {
		return "", "", errRepo
	}
	if strings.HasPrefix(repo, "file://") {
		return "", "", errRemoteRepo
	}
	name := nameOf(repo)
	if !repoName.MatchString(name) || name == "." || name == ".." {
		return "", "", errRepo
	}
	return repo, name, nil
}

func hasDotPart(repo string) bool {
	for _, part := range strings.Split(repo, "/") {
		if strings.Trim(part, ".") == "" {
			return true
		}
	}
	return false
}

func nameToClose(repo string) (string, error) {
	if repoName.MatchString(strings.TrimSpace(repo)) {
		return strings.TrimSuffix(strings.TrimSpace(repo), ".git"), nil
	}
	_, name, err := ParseRepo(repo)
	return name, err
}

func nameOf(repo string) string {
	trimmed := strings.TrimSuffix(strings.TrimRight(repo, "/"), ".git")
	cut := strings.LastIndexAny(trimmed, "/:")
	return trimmed[cut+1:]
}

func branchOf(slug string) (string, error) {
	cleaned := strings.Trim(notSlug.ReplaceAllString(strings.ToLower(strings.TrimPrefix(slug, branchStart)), "-"), "-")
	if len(cleaned) > maxSlugLength {
		cleaned = strings.TrimRight(cleaned[:maxSlugLength], "-")
	}
	if cleaned == "" {
		return "", errSlug
	}
	return branchStart + cleaned, nil
}
