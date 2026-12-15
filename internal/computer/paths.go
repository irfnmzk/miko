package computer

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

func (computer *Computer) BoxPath(hostPath string) (string, error) {
	if relative, inside := relativeTo(computer.options.HostRoot, hostPath); inside {
		return path.Join(BoxBotsRoot, filepath.ToSlash(relative)), nil
	}
	if strings.HasPrefix(hostPath, "/") {
		return path.Clean(hostPath), nil
	}
	return "", fmt.Errorf("%s is not a path on the computer", hostPath)
}

func relativeTo(root string, target string) (string, bool) {
	if root == "" || !filepath.IsAbs(target) {
		return "", false
	}
	relative, err := filepath.Rel(root, target)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", false
	}
	return relative, true
}

func botOfBoxPath(boxPath string) (string, bool) {
	relative, inside := strings.CutPrefix(path.Clean(boxPath), BoxBotsRoot+"/")
	if !inside {
		return "", false
	}
	botID, _, _ := strings.Cut(relative, "/")
	return botID, botIDPattern.MatchString(botID)
}

func BotHome(botID string) string {
	return path.Join(BoxBotsRoot, botID, "home")
}
