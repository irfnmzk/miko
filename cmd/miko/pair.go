package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"path/filepath"
	"strings"

	"github.com/irfnmzk/miko/internal/auth"
	"github.com/irfnmzk/miko/internal/store"
	"github.com/irfnmzk/miko/internal/workspace"
)

func pair(arguments []string) error {
	flags := flag.NewFlagSet("pair", flag.ExitOnError)
	home := flags.String("home", defaultHome(), "folder where miko keeps its state")
	address := flags.String("url", environmentOr("MIKO_URL", "http://127.0.0.1:7420"), "address people open miko at, such as https://miko.example.ts.net")
	flags.Parse(arguments)
	prepared, err := workspace.PrepareHome(*home)
	if err != nil {
		return err
	}
	database, err := store.Open(filepath.Join(prepared, "miko.db"))
	if err != nil {
		return err
	}
	defer database.Close()
	code, _, err := auth.NewService(auth.Options{Store: database}).NewPairingCode(context.Background())
	if err != nil {
		return err
	}
	fmt.Printf("Open this link on the device to sign in as the workspace owner (works once, for %d minutes):\n\n  %s\n\n", int(auth.PairingLifetime.Minutes()), pairingLink(*address, code))
	return nil
}

func offerFirstSignIn(running *workspace.Workspace, address string) {
	ctx := context.Background()
	if running.HasSignIns(ctx) {
		return
	}
	code, err := running.NewPairingCode(ctx)
	if err != nil {
		log.Printf("make the first pairing link: %v", err)
		return
	}
	log.Printf("No one is signed in yet. Open this link to set up the workspace as its owner (works once, for %d minutes; `miko pair` makes another):\n\n  %s\n", int(auth.PairingLifetime.Minutes()), pairingLink(address, code))
}

func publicAddress(configured string, listening string) string {
	if configured != "" {
		return configured
	}
	host, port, err := net.SplitHostPort(listening)
	if err != nil {
		return "http://" + listening
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
		host = "localhost"
	}
	return "http://" + net.JoinHostPort(host, port)
}

func pairingLink(address string, code string) string {
	return strings.TrimRight(address, "/") + "/pair#code=" + code
}
