package agent

import (
	"context"
	"errors"
	"log"

	"golang.org/x/crypto/ssh"
)

type Settings struct {
	Server      string
	JoinToken   string
	StateFolder string
	Image       string
}

func Start(ctx context.Context, settings Settings) error {
	if settings.Server == "" {
		return errors.New("set MIKO_SERVER to miko's address, like https://miko.example.com")
	}
	state := State{Folder: settings.StateFolder}
	if err := state.Prepare(); err != nil {
		return err
	}
	hostKey, err := LoadHostKey(state.HostKeyPath())
	if err != nil {
		return err
	}
	link, err := linkFor(ctx, state, settings, hostKey)
	if err != nil {
		return err
	}
	running, err := New(link, hostKey, settings.Image)
	if err != nil {
		return err
	}
	err = running.Run(ctx)
	if errors.Is(err, ErrForgotten) {
		state.ForgetLink()
		return errors.New("this computer was removed from miko; start it again with a new join token")
	}
	if errors.Is(err, ErrNoLimits) {
		return errors.New("miko needs CPU and memory limits on this computer; start the container again with --cpus and --memory (or Kubernetes resource limits)")
	}
	if errors.Is(err, ErrRefused) {
		return errors.New("miko can't use this image version; pull the image miko shows in Settings → Computers")
	}
	return err
}

func linkFor(ctx context.Context, state State, settings Settings, hostKey ssh.Signer) (Link, error) {
	saved, found, err := state.ReadLink()
	if err != nil {
		return Link{}, err
	}
	if found && saved.Server == settings.Server {
		return saved, nil
	}
	if settings.JoinToken == "" {
		return Link{}, errors.New("set MIKO_JOIN_TOKEN to the join token from Settings → Computers")
	}
	link, err := Join(ctx, settings.Server, settings.JoinToken, hostKey, settings.Image)
	if err != nil {
		return Link{}, err
	}
	if err := state.SaveLink(link); err != nil {
		return Link{}, err
	}
	log.Printf("joined %s as computer %s", settings.Server, link.ComputerID)
	return link, nil
}
