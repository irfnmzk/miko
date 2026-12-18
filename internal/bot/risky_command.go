package bot

import (
	"regexp"
	"strings"
)

const (
	reasonDeletes  = "deletes files outside your home"
	reasonInstalls = "installs software"
	reasonPushes   = "pushes code"
	reasonAdmin    = "runs as administrator"
	reasonSystem   = "changes system settings"
)

var (
	commandSeparators = regexp.MustCompile(`&&|\|\||[;|\n]`)
	installers        = map[string]bool{"apt": true, "apt-get": true, "dnf": true, "yum": true, "zypper": true, "pacman": true, "snap": true, "flatpak": true, "brew": true, "winget": true, "choco": true, "scoop": true, "rpm-ostree": true}
	changingActions   = map[string]bool{"install": true, "in": true, "reinstall": true, "add": true, "upgrade": true, "update": true, "up": true, "refresh": true, "dist-upgrade": true, "full-upgrade": true, "uninstall": true, "remove": true, "rm": true, "erase": true, "purge": true, "autoremove": true, "import": true}
	adminCommands     = map[string]bool{"sudo": true, "su": true, "doas": true, "pkexec": true, "runas": true}
	systemCommands    = map[string]bool{"systemctl": true, "shutdown": true, "reboot": true, "poweroff": true, "mkfs": true, "dd": true, "reg": true, "netsh": true, "sc": true, "sc.exe": true, "launchctl": true, "set-executionpolicy": true, "defaults": true, "gsettings": true, "bcdedit": true, "diskpart": true, "stop-computer": true, "restart-computer": true, "loginctl": true}
	deleteCommands    = map[string]bool{"rm": true, "rmdir": true, "del": true, "erase": true, "rd": true, "remove-item": true, "ri": true}
)

func riskyCommand(line string) (string, bool) {
	for _, part := range commandSeparators.Split(line, -1) {
		if reason, risky := riskyPart(strings.Fields(part)); risky {
			return reason, true
		}
	}
	return "", false
}

func riskyPart(words []string) (string, bool) {
	words = withoutEnvironment(words)
	if len(words) == 0 {
		return "", false
	}
	name := commandName(words[0])
	arguments := words[1:]
	switch {
	case adminCommands[name] || startsElevated(name, arguments):
		return reasonAdmin, true
	case installers[name] && changesPackages(arguments), globalInstall(name, arguments):
		return reasonInstalls, true
	case name == "git" && hasWord(arguments, "push"):
		return reasonPushes, true
	case systemCommands[name]:
		return reasonSystem, true
	case deleteCommands[name] && deletesOutsideHome(arguments):
		return reasonDeletes, true
	}
	return "", false
}

func withoutEnvironment(words []string) []string {
	for len(words) > 0 && strings.Contains(words[0], "=") && !strings.HasPrefix(words[0], "-") {
		words = words[1:]
	}
	return words
}

func commandName(word string) string {
	word = strings.ToLower(strings.Trim(word, `"'()`))
	if slash := strings.LastIndexAny(word, `/\`); slash >= 0 {
		word = word[slash+1:]
	}
	return word
}

func hasWord(words []string, wanted string) bool {
	for _, word := range words {
		if strings.EqualFold(word, wanted) {
			return true
		}
	}
	return false
}

func startsElevated(name string, arguments []string) bool {
	return (name == "start-process" || name == "saps") && hasWord(arguments, "runas")
}

func changesPackages(arguments []string) bool {
	for _, argument := range arguments {
		if changingActions[strings.ToLower(argument)] || pacmanChange(argument) {
			return true
		}
	}
	return false
}

func pacmanChange(word string) bool {
	return len(word) > 1 && word[0] == '-' && word[1] != '-' && strings.ContainsAny(word[1:2], "SRU")
}

func globalInstall(name string, arguments []string) bool {
	switch name {
	case "npm", "pnpm", "yarn":
		return (hasWord(arguments, "install") || hasWord(arguments, "i") || hasWord(arguments, "add")) && (hasWord(arguments, "-g") || hasWord(arguments, "--global") || hasWord(arguments, "global"))
	case "cargo", "go", "pipx":
		return hasWord(arguments, "install")
	}
	return false
}

func deletesOutsideHome(arguments []string) bool {
	for _, argument := range arguments {
		target := strings.Trim(argument, `"'`)
		if target == "" || strings.HasPrefix(target, "-") {
			continue
		}
		if leavesHome(target) {
			return true
		}
	}
	return false
}

func leavesHome(target string) bool {
	normalized := strings.ReplaceAll(target, `\`, "/")
	if strings.HasPrefix(normalized, "/") || strings.HasPrefix(normalized, "~") || strings.HasPrefix(normalized, "$") {
		return true
	}
	if len(normalized) > 1 && normalized[1] == ':' {
		return true
	}
	for _, part := range strings.Split(normalized, "/") {
		if part == ".." {
			return true
		}
	}
	return normalized == "*" || normalized == "."
}
