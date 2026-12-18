package computer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"

	"github.com/irfnmzk/miko/internal/agent/home"
)

const (
	saveHomeScript    = `mkdir -p "$1" && exec miko-computer-agent save-home "$1"`
	readMarkerScript  = `cat "$1" 2>/dev/null || true`
	writeMarkerScript = `printf '%s\n' "$2" > "$1"`
)

func (computer *Computer) SaveHome(ctx context.Context, botID string, previousList []byte, stream io.Writer) error {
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
	if _, err := computer.inside(ctx, stream, run, "bash", "-c", saveHomeScript, "miko-save", BotHome(botID)); err != nil {
		computer.forgetIfStopped(err)
		return fmt.Errorf("save the bot's home: %w", err)
	}
	return nil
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
