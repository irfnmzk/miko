package computer

import (
	"strings"
	"sync"
)

const (
	MikoFolderName   = "miko"
	PCDataFolderName = ".miko"
)

func PCDataFolder(workspace string) string {
	return MikoFolderName + "/" + PCDataFolderName + "/" + workspace
}

type pcBotFolders struct {
	mutex sync.Mutex
	homes map[string]string
}

func (folders *pcBotFolders) home(botID string) (string, bool) {
	folders.mutex.Lock()
	defer folders.mutex.Unlock()
	home, known := folders.homes[botID]
	return home, known
}

func (folders *pcBotFolders) set(botID string, home string) {
	folders.mutex.Lock()
	defer folders.mutex.Unlock()
	if folders.homes == nil {
		folders.homes = map[string]string{}
	}
	folders.homes[botID] = home
}

func (folders *pcBotFolders) botOf(directory string) (string, bool) {
	folders.mutex.Lock()
	defer folders.mutex.Unlock()
	for botID, home := range folders.homes {
		root := strings.TrimRight(withForwardSlashes(home), "/")
		if strings.EqualFold(directory, root) || strings.HasPrefix(strings.ToLower(directory), strings.ToLower(root)+"/") {
			return botID, true
		}
	}
	return "", false
}
