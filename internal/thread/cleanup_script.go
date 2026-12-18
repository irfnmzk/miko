package thread

import "strings"

const cleanUpScript = `folder="$1"
shift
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
for repository in ./repos/*/; do
  [ -d "$repository/.git" ] && git -C "$repository" worktree prune
done
kept="$(mktemp -d)"
for page in "$@"; do
  [ -f "$folder/$page" ] || continue
  mkdir -p "$kept/$(dirname "$page")"
  mv "$folder/$page" "$kept/$page"
done
rm -rf -- "$folder"
if [ -n "$(ls -A "$kept")" ]; then
  mkdir -p "$folder"
  cp -a "$kept/." "$folder/"
fi
rm -rf -- "$kept"`

func cleanUpLine(folder string, pages []string) string {
	line := "bash -c " + shellQuote(cleanUpScript) + " miko-clean-up " + shellQuote(folder)
	for _, page := range pages {
		line += " " + shellQuote(page)
	}
	return line
}

const windowsCleanUpScript = `$worktrees = @(Get-ChildItem -LiteralPath $folder -Directory -ErrorAction SilentlyContinue)
$worktrees += @($worktrees | ForEach-Object { Get-ChildItem -LiteralPath $_.FullName -Directory -ErrorAction SilentlyContinue })
foreach ($worktree in $worktrees) {
  if (-not (Test-Path -LiteralPath (Join-Path $worktree.FullName '.git') -PathType Leaf)) { continue }
  $repository = Split-Path (git -C $worktree.FullName rev-parse --path-format=absolute --git-common-dir)
  $branch = git -C $worktree.FullName branch --show-current
  git -C $repository worktree remove --force $worktree.FullName
  if (-not $branch) { continue }
  $default = git -C $repository symbolic-ref --quiet refs/remotes/origin/HEAD
  if ($LASTEXITCODE -ne 0) { continue }
  git -C $repository merge-base --is-ancestor $branch $default
  if ($LASTEXITCODE -eq 0) { git -C $repository branch -D $branch }
}
Get-ChildItem -LiteralPath repos -Directory -ErrorAction SilentlyContinue | Where-Object { Test-Path -LiteralPath (Join-Path $_.FullName '.git') } | ForEach-Object { git -C $_.FullName worktree prune }
$kept = Join-Path ([IO.Path]::GetTempPath()) ([IO.Path]::GetRandomFileName())
New-Item -ItemType Directory -Force -Path $kept | Out-Null
foreach ($page in $pages) {
  $source = Join-Path $folder $page
  if (-not (Test-Path -LiteralPath $source -PathType Leaf)) { continue }
  $target = Join-Path $kept $page
  New-Item -ItemType Directory -Force -Path (Split-Path $target) | Out-Null
  Move-Item -LiteralPath $source -Destination $target -Force
}
Remove-Item -LiteralPath $folder -Recurse -Force -ErrorAction SilentlyContinue
if (Get-ChildItem -LiteralPath $kept -Force) {
  New-Item -ItemType Directory -Force -Path $folder | Out-Null
  Copy-Item -Path (Join-Path $kept '*') -Destination $folder -Recurse -Force
}
Remove-Item -LiteralPath $kept -Recurse -Force
exit 0`

func cleanUpWindowsLine(folder string, pages []string) string {
	quoted := make([]string, 0, len(pages))
	for _, page := range pages {
		quoted = append(quoted, powerShellQuote(page))
	}
	return "$folder = " + powerShellQuote(folder) + "\n$pages = @(" + strings.Join(quoted, ", ") + ")\n" + windowsCleanUpScript
}

func powerShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
