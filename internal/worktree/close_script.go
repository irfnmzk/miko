package worktree

const closeScript = `set -u
store="$1"; target="$2"; branch="$3"
case "$target" in /*) ;; *) target="$PWD/$target" ;; esac
export GIT_TERMINAL_PROMPT=0
if [ -e "$target/.git" ] && [ -n "$(git -C "$target" status --porcelain)" ]; then
  echo "$target has uncommitted changes: commit them or discard them first" >&2
  exit 3
fi
if command -v gh >/dev/null 2>&1; then
  git -c 'credential.https://github.com.helper=!gh auth git-credential' -C "$store" fetch --quiet --prune origin 2>/dev/null
else
  git -C "$store" fetch --quiet --prune origin 2>/dev/null
fi
if [ -e "$target" ]; then
  git -C "$store" worktree remove --force "$target" || exit 1
fi
git -C "$store" worktree prune
rmdir "$(dirname "$target")" 2>/dev/null
base="$(git -C "$store" symbolic-ref --quiet refs/remotes/origin/HEAD)"
pushed="refs/remotes/origin/$branch"
if [ -n "$base" ] && git -C "$store" merge-base --is-ancestor "$branch" "$base" 2>/dev/null; then
  git -C "$store" branch -D --quiet "$branch" && echo deleted && exit 0
fi
if git -C "$store" rev-parse --verify --quiet "$pushed" >/dev/null && git -C "$store" merge-base --is-ancestor "$branch" "$pushed" 2>/dev/null; then
  git -C "$store" branch -D --quiet "$branch" && echo deleted && exit 0
fi
echo kept`

const windowsCloseScript = `$env:GIT_TERMINAL_PROMPT = '0'
if (-not [IO.Path]::IsPathRooted($target)) { $target = Join-Path (Get-Location) $target }
if (Test-Path -LiteralPath (Join-Path $target '.git')) {
  $changes = git -C $target status --porcelain
  if ($changes) {
    [Console]::Error.WriteLine("$target has uncommitted changes: commit them or discard them first")
    exit 3
  }
}
if (Get-Command gh -ErrorAction SilentlyContinue) {
  git -c 'credential.https://github.com.helper=!gh auth git-credential' -C $store fetch --quiet --prune origin 2>$null
} else {
  git -C $store fetch --quiet --prune origin 2>$null
}
if (Test-Path -LiteralPath $target) {
  git -C $store worktree remove --force $target
  if ($LASTEXITCODE) { exit 1 }
}
git -C $store worktree prune
$owner = Split-Path $target
if ((Test-Path -LiteralPath $owner) -and -not (Get-ChildItem -LiteralPath $owner -Force)) { Remove-Item -LiteralPath $owner -Force }
$base = git -C $store symbolic-ref --quiet refs/remotes/origin/HEAD
if ($base) {
  git -C $store merge-base --is-ancestor $branch $base 2>$null
  if ($LASTEXITCODE -eq 0) { git -C $store branch -D --quiet $branch; Write-Output deleted; exit 0 }
}
git -C $store rev-parse --verify --quiet "refs/remotes/origin/$branch" | Out-Null
if ($LASTEXITCODE -eq 0) {
  git -C $store merge-base --is-ancestor $branch "refs/remotes/origin/$branch" 2>$null
  if ($LASTEXITCODE -eq 0) { git -C $store branch -D --quiet $branch; Write-Output deleted; exit 0 }
}
Write-Output kept
exit 0`

func closeLine(store string, target string, branch string) string {
	return "bash -c " + shellQuote(closeScript) + " miko-close-worktree " + shellQuote(store) + " " + shellQuote(target) + " " + shellQuote(branch)
}

func closeWindowsLine(store string, target string, branch string) string {
	return "$store = " + powerShellQuote(store) + "\n$target = " + powerShellQuote(target) + "\n$branch = " + powerShellQuote(branch) + "\n" + windowsCloseScript
}
