package bot

import "testing"

func TestRiskyCommandsOnAPCNeedTheUsersApproval(t *testing.T) {
	for line, want := range map[string]string{
		"sudo apt update":                        reasonAdmin,
		"apt-get install -y ffmpeg":              reasonInstalls,
		"winget install Git.Git":                 reasonInstalls,
		"npm install -g typescript":              reasonInstalls,
		"cd repo && git push origin main":        reasonPushes,
		"systemctl restart nginx":                reasonSystem,
		"rm -rf ~/Documents":                     reasonDeletes,
		"rm -rf ../other-bot":                    reasonDeletes,
		`Remove-Item -Recurse C:\Users\me\Notes`: reasonDeletes,
		"Start-Process powershell -Verb RunAs":   reasonAdmin,
		"FOO=1 /usr/bin/sudo ls":                 reasonAdmin,
		"winget upgrade --all":                   reasonInstalls,
		"brew uninstall node":                    reasonInstalls,
		"pacman -Syu":                            reasonInstalls,
	} {
		reason, risky := riskyCommand(line)
		if !risky || reason != want {
			t.Errorf("%q: risky %v, reason %q; want %q", line, risky, reason, want)
		}
	}
}

func TestEverydayCommandsOnAPCRunWithoutAsking(t *testing.T) {
	for _, line := range []string{
		"ls -la",
		"git status && git commit -m 'notes'",
		"rm -rf build node_modules",
		"rm notes/old.md",
		"npm install",
		"python3 script.py | head",
		"Get-ChildItem",
		"winget --version",
		"winget list rust",
		"brew list",
		"pacman -Qi git",
		"$items = 'rustup','cargo','winget'; foreach ($i in $items) { Get-Command $i -ErrorAction SilentlyContinue }",
	} {
		if reason, risky := riskyCommand(line); risky {
			t.Errorf("%q was risky: %s", line, reason)
		}
	}
}
