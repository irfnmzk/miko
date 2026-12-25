package computer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/agent/home"
)

const (
	saveHomeScript    = `mkdir -p "$1" && exec miko-computer-agent save-home "$1"`
	readMarkerScript  = `cat "$1" 2>/dev/null || true`
	guardedSaveScript = `[ "$(cat "$2" 2>/dev/null || echo 0)" -ge "$3" ] || exit 9; exec miko-computer-agent save-home "$1"`
	unsavedScript     = `command -v miko-unsaved >/dev/null && [ -d "$1" ] || { echo "[]"; exit 0; }; exec miko-unsaved "$1"`
	writeMarkerScript = `printf '%s\n' "$2" > "$1"`
)

const (
	missingSaveExitCode = 9
	unsavedTimeout      = time.Minute
)

var ErrHomeNotRestored = errors.New("the computer doesn't hold the bot's last save")

func (computer *Computer) SaveHome(ctx context.Context, botID string, previousList []byte, lastSave int, stream io.Writer) error {
	if computer.options.PC {
		return ErrNotOnPC
	}
	if !botIDPattern.MatchString(botID) {
		return errors.New("invalid bot id")
	}
	if err := computer.Ensure(ctx); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, moveTimeout)
	defer cancel()
	run := execution{input: bytes.NewReader(previousList)}
	command := []string{"bash", "-c", saveHomeScript, "miko-save", BotHome(botID)}
	if computer.options.Wake != nil && lastSave > 0 {
		command = []string{"bash", "-c", guardedSaveScript, "miko-save", BotHome(botID), markerPath(botID), strconv.Itoa(lastSave)}
	}
	if _, err := computer.inside(ctx, stream, run, command...); err != nil {
		if exitCodeOf(err) == missingSaveExitCode {
			return ErrHomeNotRestored
		}
		computer.forgetIfStopped(err)
		return fmt.Errorf("save the bot's home: %w", err)
	}
	return nil
}

func (computer *Computer) UnsavedItems(ctx context.Context, botID string) ([]home.UnsavedItem, error) {
	if computer.options.PC {
		return nil, ErrNotOnPC
	}
	if !botIDPattern.MatchString(botID) {
		return nil, errors.New("invalid bot id")
	}
	ctx, cancel := context.WithTimeout(ctx, unsavedTimeout)
	defer cancel()
	output, err := computer.inside(ctx, nil, execution{}, "bash", "-c", unsavedScript, "miko-unsaved", BotHome(botID))
	if err != nil {
		return nil, fmt.Errorf("list what isn't saved: %w", err)
	}
	items := []home.UnsavedItem{}
	if err := json.Unmarshal(output, &items); err != nil {
		return nil, fmt.Errorf("list what isn't saved: %w", err)
	}
	return items, nil
}

func (computer *Computer) SavedNumber(ctx context.Context, botID string) (int, error) {
	if computer.options.PC {
		return 0, ErrNotOnPC
	}
	if !botIDPattern.MatchString(botID) {
		return 0, errors.New("invalid bot id")
	}
	if err := computer.Ensure(ctx); err != nil {
		return 0, err
	}
	output, err := computer.inside(ctx, nil, execution{}, "bash", "-c", readMarkerScript, "miko-marker", markerPath(botID))
	if err != nil {
		return 0, fmt.Errorf("read the saved marker: %w", err)
	}
	number, err := strconv.Atoi(strings.TrimSpace(string(output)))
	if err != nil {
		return 0, nil
	}
	return number, nil
}

func (computer *Computer) WriteSavedNumber(ctx context.Context, botID string, number int) error {
	if computer.options.PC {
		return ErrNotOnPC
	}
	if !botIDPattern.MatchString(botID) {
		return errors.New("invalid bot id")
	}
	if _, err := computer.inside(ctx, nil, execution{}, "bash", "-c", writeMarkerScript, "miko-marker", markerPath(botID), strconv.Itoa(number)); err != nil {
		return fmt.Errorf("write the saved marker: %w", err)
	}
	return nil
}

func (computer *Computer) RemoveVolume(ctx context.Context) error {
	if computer.options.PC {
		return nil
	}
	if computer.options.Standalone || computer.options.Volume == "" {
		return nil
	}
	if _, err := computer.docker(ctx, nil, "volume", "rm", "--force", computer.options.Volume); err != nil {
		return fmt.Errorf("remove the computer's volume: %w", err)
	}
	return nil
}

func markerPath(botID string) string {
	return path.Join(BotHome(botID), home.MarkerFile)
}
