package worktree

import "strings"

const openScript = `set -eu
source="$1"; store="$2"; target="$3"; branch="$4"
case "$target" in /*) ;; *) target="$PWD/$target" ;; esac
export GIT_TERMINAL_PROMPT=0
remote_git() {
  if command -v gh >/dev/null 2>&1; then
    git -c 'credential.https://github.com.helper=!gh auth git-credential' "$@"
  else
    git "$@"
  fi
}
if [ -d "$store" ]; then
  current="$(git -C "$store" remote get-url origin)"
  if [ "${current%.git}" != "${source%.git}" ]; then
    echo "$store already holds $current, not $source" >&2
    exit 3
  fi
else
  mkdir -p "$(dirname "$store")"
  remote_git clone --bare --quiet "$source" "$store"
  git -C "$store" config remote.origin.fetch '+refs/heads/*:refs/remotes/origin/*'
fi
remote_git -C "$store" fetch --quiet --prune origin
remote_git -C "$store" remote set-head origin --auto >/dev/null
base="$(git -C "$store" symbolic-ref --short refs/remotes/origin/HEAD)"
mkdir -p "$(dirname "$target")"
git -C "$store" worktree add --quiet --no-track -b "$branch" "$target" "$base"
printf '%s\n' "$base"`

const windowsOpenScript = `$env:GIT_TERMINAL_PROMPT = '0'
if (-not [IO.Path]::IsPathRooted($target)) { $target = Join-Path (Get-Location) $target }
function Invoke-RemoteGit {
  if (Get-Command gh -ErrorAction SilentlyContinue) { git -c 'credential.https://github.com.helper=!gh auth git-credential' @args } else { git @args }
  if ($LASTEXITCODE) { exit $LASTEXITCODE }
}
function Invoke-LocalGit {
  git @args
  if ($LASTEXITCODE) { exit $LASTEXITCODE }
}
if (Test-Path -LiteralPath $store) {
  $current = git -C $store remote get-url origin
  $currentSource = $current -replace '\.git$', ''
  $wantedSource = $source -replace '\.git$', ''
  if ($currentSource -ne $wantedSource) {
    [Console]::Error.WriteLine("$store already holds $current, not $source")
    exit 3
  }
} else {
  New-Item -ItemType Directory -Force -Path (Split-Path $store) | Out-Null
  Invoke-RemoteGit clone --bare --quiet $source $store
  Invoke-LocalGit -C $store config remote.origin.fetch '+refs/heads/*:refs/remotes/origin/*'
}
Invoke-RemoteGit -C $store fetch --quiet --prune origin
Invoke-RemoteGit -C $store remote set-head origin --auto | Out-Null
$base = git -C $store symbolic-ref --short refs/remotes/origin/HEAD
if ($LASTEXITCODE) { exit $LASTEXITCODE }
New-Item -ItemType Directory -Force -Path (Split-Path $target) | Out-Null
Invoke-LocalGit -C $store worktree add --quiet --no-track -b $branch $target $base
Write-Output $base
exit 0`

func openLine(source string, store string, target string, branch string) string {
	return "bash -c " + shellQuote(openScript) + " miko-open-worktree " + shellQuote(source) + " " + shellQuote(store) + " " + shellQuote(target) + " " + shellQuote(branch)
}

func openWindowsLine(source string, store string, target string, branch string) string {
	return "$source = " + powerShellQuote(source) + "\n$store = " + powerShellQuote(store) + "\n$target = " + powerShellQuote(target) + "\n$branch = " + powerShellQuote(branch) + "\n" + windowsOpenScript
}

func powerShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
