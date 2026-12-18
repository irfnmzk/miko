package fleet

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/irfnmzk/miko/internal/computer"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	maxFolderNameLength = 40
	fallbackFolderName  = "Bot"
	folderNameAttempts  = 100
)

var reservedWindowsNames = map[string]bool{"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true, "com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true, "lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true}

func (service *Service) ensurePCFolder(ctx context.Context, botID string, computerID string, target *computer.Computer) error {
	if target.HasBotFolderOnPC(botID) {
		return nil
	}
	name, err := service.options.Store.PCBotFolder(ctx, computerID, botID)
	if errors.Is(err, store.ErrNotFound) {
		name, err = service.newPCFolder(ctx, botID, computerID, target)
	}
	if err != nil {
		return err
	}
	_, err = target.UseBotFolderOnPC(ctx, botID, name)
	return err
}

func (service *Service) newPCFolder(ctx context.Context, botID string, computerID string, target *computer.Computer) (string, error) {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "", err
	}
	used, err := service.options.Store.PCBotFolderNames(ctx, computerID)
	if err != nil {
		return "", err
	}
	name, err := freeFolderName(folderNameOf(bot.Name), used, func(candidate string) (bool, error) {
		return target.FolderNameTakenOnPC(ctx, candidate)
	})
	if err != nil {
		return "", err
	}
	if err := service.options.Store.SavePCBotFolder(ctx, computerID, botID, name); err != nil {
		return "", err
	}
	return name, nil
}

func freeFolderName(base string, used []string, takenOnDisk func(string) (bool, error)) (string, error) {
	taken := map[string]bool{}
	for _, name := range used {
		taken[strings.ToLower(name)] = true
	}
	for attempt := 1; attempt <= folderNameAttempts; attempt++ {
		candidate := base
		if attempt > 1 {
			candidate = fmt.Sprintf("%s %d", base, attempt)
		}
		if taken[strings.ToLower(candidate)] {
			continue
		}
		onDisk, err := takenOnDisk(candidate)
		if err != nil {
			return "", err
		}
		if !onDisk {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("no free folder name for %s", base)
}

func folderNameOf(botName string) string {
	var builder strings.Builder
	for _, character := range botName {
		if unicode.IsControl(character) || strings.ContainsRune(`<>:"/\|?*`, character) {
			continue
		}
		builder.WriteRune(character)
	}
	name := strings.Trim(strings.Join(strings.Fields(builder.String()), " "), " .")
	if runes := []rune(name); len(runes) > maxFolderNameLength {
		name = strings.Trim(string(runes[:maxFolderNameLength]), " .")
	}
	if name == "" {
		return fallbackFolderName
	}
	if reservedWindowsNames[strings.ToLower(name)] {
		return name + " bot"
	}
	return name
}
