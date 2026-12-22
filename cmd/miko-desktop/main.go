//go:build desktop

package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"

	"github.com/irfnmzk/miko/internal/desktop"
	"github.com/irfnmzk/miko/internal/workspace"
)

func main() {
	settings, replaced := readSettings()
	desktop.WaitForReplacedProcess(replaced)
	if err := desktop.Run(settings); err != nil {
		log.Fatal(err)
	}
}

func readSettings() (workspace.Settings, int) {
	settings := workspace.Settings{Desktop: true}
	var listen string
	var replaced int
	flag.StringVar(&settings.Home, "home", defaultHome(), "folder where miko keeps its state")
	flag.StringVar(&listen, "listen", "", "address to listen on; empty keeps the port saved in the home, or picks a free one")
	flag.StringVar(&settings.KiroCommand, "kiro", "kiro-cli", "kiro-cli executable")
	flag.StringVar(&settings.ContainerCommand, "container", "docker", "container command for the local machine (docker or podman); the other one is tried when this one isn't installed")
	flag.IntVar(&replaced, "after", 0, "process id of the miko this one replaces after an update; start once it has quit")
	flag.Bool("Embedding", false, "set by Windows when a click on a notification starts miko")
	flag.Parse()
	if listen != "" {
		settings.Listen = listenOn(listen)
	}
	return settings, replaced
}

func defaultHome() string {
	if home := os.Getenv("MIKO_HOME"); home != "" {
		return home
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return ".miko"
	}
	return filepath.Join(userHome, ".miko")
}

func listenOn(address string) func() (net.Listener, error) {
	return func() (net.Listener, error) {
		listener, err := net.Listen("tcp", address)
		if err != nil {
			return nil, fmt.Errorf("listen on %s: %w", address, err)
		}
		return listener, nil
	}
}
