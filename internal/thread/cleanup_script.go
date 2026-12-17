package thread

import "strings"

const cleanUpScript = `folder="$1"
for worktree in "$folder"/* "$folder"/*/*; do
  [ -f "$worktree/.git" ] || continue
  repository="$(dirname "$(git -C "$worktree" rev-parse --path-format=absolute --git-common-dir)")"
  branch="$(git -C "$worktree" branch --show-current)"
  git -C "$repository" worktree remove --force "$worktree"
  [ -n "$branch" ] || continue
  default="$(git -C "$repository" symbolic-ref --quiet refs/remotes/origin/HEAD)" || continue
  if git -C "$repository" merge-base --is-ancestor "$branch" "$default"; then
    git -C "$repository" branch -D "$branch"
  fi
done
for repository in "$HOME"/repos/*/; do
  [ -d "$repository/.git" ] && git -C "$repository" worktree prune
done
rm -rf -- "$folder"`

func cleanUpLine(folder string) string {
	return "bash -c " + shellQuote(cleanUpScript) + " miko-clean-up " + shellQuote(folder)
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
