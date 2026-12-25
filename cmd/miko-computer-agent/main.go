package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/irfnmzk/miko/internal/agent"
	"github.com/irfnmzk/miko/internal/agent/home"
	"github.com/irfnmzk/miko/internal/agent/login"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if len(os.Args) == 3 && os.Args[1] == "fill-login" {
		if err := login.Run(ctx, os.Args[2], os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "save-home" {
		if err := home.Save(os.Args[2], os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "unsaved-home" {
		if err := home.WriteUnsaved(os.Stdout, os.Args[2]); err != nil {
			log.Fatal(err)
		}
		return
	}
	settings := agent.Settings{
		Server:      os.Getenv("MIKO_SERVER"),
		JoinToken:   os.Getenv("MIKO_JOIN_TOKEN"),
		StateFolder: stateFolder(),
		Image:       os.Getenv("MIKO_IMAGE_TAG"),
	}
	if err := agent.Start(ctx, settings); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

func stateFolder() string {
	if folder := os.Getenv("MIKO_AGENT_STATE"); folder != "" {
		return folder
	}
	return "/home/miko/.miko-agent"
}
