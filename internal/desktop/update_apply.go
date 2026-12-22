package desktop

import (
	"context"
	"log"
	"strconv"
	"strings"
	"time"
)

const (
	updateInstallLimit = 15 * time.Minute
	progressUpdating   = "updating"
	afterFlag          = "--after"
)

func (opened *shell) startUpdating() (availableUpdate, bool) {
	opened.mutex.Lock()
	defer opened.mutex.Unlock()
	if opened.update == nil || opened.update.UpdatedBy != updatedByApp || opened.update.Progress != "" {
		return availableUpdate{}, false
	}
	opened.update.Progress = progressUpdating
	opened.update.Problem = ""
	return *opened.update, true
}

func (opened *shell) stopUpdating(problem string) {
	opened.mutex.Lock()
	if opened.update != nil {
		opened.update.Progress = ""
		opened.update.Problem = problem
	}
	opened.mutex.Unlock()
	opened.announceState()
}

func (opened *shell) installUpdate(ctx context.Context, installer *updateInstaller, restart func() error) {
	update, started := opened.startUpdating()
	if !started {
		return
	}
	opened.announceState()
	ctx, cancel := context.WithTimeout(ctx, updateInstallLimit)
	defer cancel()
	if err := installer.apply(ctx, update); err != nil {
		log.Printf("update to %s: %v", update.Version, err)
		opened.stopUpdating(err.Error())
		return
	}
	log.Printf("updated to %s; restarting", update.Version)
	if err := restart(); err != nil {
		log.Printf("restart after the update: %v", err)
		opened.stopUpdating("miko " + update.Version + " is installed. Quit and open miko again to use it.")
	}
}

func replacementArguments(arguments []string, pid int) []string {
	kept := []string{afterFlag, strconv.Itoa(pid)}
	for index := 0; index < len(arguments); index++ {
		argument := arguments[index]
		if argument == afterFlag || argument == "-after" {
			index++
			continue
		}
		if strings.HasPrefix(argument, afterFlag+"=") || strings.HasPrefix(argument, "-after=") {
			continue
		}
		kept = append(kept, argument)
	}
	return kept
}
