package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/irfnmzk/miko/internal/workspace"
)

type configuration struct {
	home                  string
	listen                string
	address               string
	allowHosts            string
	kiroCommand           string
	containerCommand      string
	localMachine          bool
	computerImage         string
	allowLocalConnections bool
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "pair" {
		if err := pair(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(readConfiguration()); err != nil {
		log.Fatal(err)
	}
}

func readConfiguration() configuration {
	var settings configuration
	flag.StringVar(&settings.home, "home", defaultHome(), "folder where miko keeps its state")
	flag.StringVar(&settings.listen, "listen", environmentOr("MIKO_LISTEN", "127.0.0.1:7420"), "address the web interface listens on; also MIKO_LISTEN")
	flag.StringVar(&settings.address, "url", os.Getenv("MIKO_URL"), "address people open miko at, such as https://miko.example.ts.net; used in pairing links and in standalone computers' join commands; also MIKO_URL")
	flag.StringVar(&settings.allowHosts, "allow-host", "", "extra host names the web interface answers, comma separated, such as the name tailscale serve gives this machine")
	flag.StringVar(&settings.kiroCommand, "kiro", "kiro-cli", "kiro-cli executable")
	flag.StringVar(&settings.containerCommand, "container", "docker", "container command that runs the bots' computer (docker or podman)")
	flag.BoolVar(&settings.localMachine, "local-machine", false, "let this machine run bots' computers as well; needs docker or podman here")
	flag.BoolVar(&settings.localMachine, "built-in-computer", false, "old name of --local-machine")
	flag.StringVar(&settings.computerImage, "computer-image", "", "use this local computer image instead of pulling the published one, such as miko-computer:dev from make computer-image")
	flag.BoolVar(&settings.allowLocalConnections, "allow-local-connections", false, "let bots connect to MCP servers on this machine over plain http, for development")
	flag.Parse()
	return settings
}

func environmentOr(name string, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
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

const shutdownTimeout = 15 * time.Second

func run(settings configuration) error {
	running, err := workspace.Start(workspace.Settings{
		Home:                  settings.home,
		Listen:                listenOn(settings.listen),
		AllowedHosts:          strings.Split(settings.allowHosts, ","),
		KiroCommand:           settings.kiroCommand,
		ContainerCommand:      settings.containerCommand,
		LocalMachine:          settings.localMachine,
		ComputerImage:         settings.computerImage,
		PublicURL:             settings.address,
		AllowLocalConnections: settings.allowLocalConnections,
		CloudComputers:        os.Getenv(workspace.CloudComputersVariable) == "1",
	})
	if err != nil {
		return err
	}
	log.Printf("miko is running at http://%s (home %s)", running.Address(), settings.home)
	offerFirstSignIn(running, publicAddress(settings.address, running.Address()))

	interrupted, stopListening := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopListening()
	var failure error
	select {
	case failure = <-running.Failed():
	case <-interrupted.Done():
	}
	return errors.Join(failure, stopEverything(running))
}

func stopEverything(running *workspace.Workspace) error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	stopErr := running.Stop(ctx)
	computerErr := running.StopComputer(ctx)
	if computerErr != nil {
		computerErr = fmt.Errorf("stop computer: %w", computerErr)
	}
	return errors.Join(stopErr, computerErr)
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
