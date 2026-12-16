package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/irfnmzk/miko/internal/agent"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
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
