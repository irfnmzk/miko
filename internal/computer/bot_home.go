package computer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"time"
)

const (
	moveTimeout      = 2 * time.Hour
	exportHomeScript = `mkdir -p "$1/home" && cd "$1" && tar -cf - home`
	importHomeScript = `mkdir -p "$1" && chown miko:miko "$2" "$1" && cd "$1" && rm -rf home && tar -xf - && chown -R miko:miko home`
)

func (computer *Computer) ExportBotHome(ctx context.Context, botID string, archive io.Writer) error {
	if !botIDPattern.MatchString(botID) {
		return errors.New("invalid bot id")
	}
	if err := computer.Ensure(ctx); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, moveTimeout)
	defer cancel()
	folder := path.Join(BoxBotsRoot, botID)
	if err := computer.stream(ctx, nil, archive, "exec", computer.options.Name, "bash", "-c", exportHomeScript, "miko-export", folder); err != nil {
		return fmt.Errorf("pack the bot's home: %w", err)
	}
	return nil
}

func (computer *Computer) ImportBotHome(ctx context.Context, botID string, archive io.Reader) error {
	if !botIDPattern.MatchString(botID) {
		return errors.New("invalid bot id")
	}
	if err := computer.Ensure(ctx); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, moveTimeout)
	defer cancel()
	folder := path.Join(BoxBotsRoot, botID)
	if err := computer.stream(ctx, archive, io.Discard, "exec", "--interactive", "--user", "root", computer.options.Name, "bash", "-c", importHomeScript, "miko-import", folder, BoxBotsRoot); err != nil {
		return fmt.Errorf("unpack the bot's home: %w", err)
	}
	return nil
}

func (computer *Computer) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if _, err := computer.docker(ctx, nil, "info"); err != nil {
		return err
	}
	return nil
}

func BotOfPath(hostRoot string, anyPath string) (string, bool) {
	if relative, inside := relativeTo(hostRoot, anyPath); inside {
		return botOfBoxPath(path.Join(BoxBotsRoot, filepath.ToSlash(relative)))
	}
	return botOfBoxPath(anyPath)
}
