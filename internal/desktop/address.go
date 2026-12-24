package desktop

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
)

const settingsFile = "desktop.json"

type savedSettings struct {
	Port            int              `json:"port"`
	Mode            string           `json:"mode,omitempty"`
	Server          string           `json:"server,omitempty"`
	Servers         []string         `json:"servers,omitempty"`
	Updates         savedUpdateCheck `json:"updates,omitzero"`
	DismissedUpdate string           `json:"dismissedUpdate,omitempty"`
}

func (saved *savedSettings) remember(server string) {
	for _, known := range saved.Servers {
		if known == server {
			return
		}
	}
	saved.Servers = append(saved.Servers, server)
}

func (saved *savedSettings) forget(server string) {
	kept := []string{}
	for _, known := range saved.Servers {
		if known != server {
			kept = append(kept, known)
		}
	}
	saved.Servers = kept
	if saved.Server == server {
		saved.Mode, saved.Server = "", ""
	}
}

func (saved savedSettings) knows(server string) bool {
	for _, known := range saved.Servers {
		if known == server {
			return true
		}
	}
	return false
}

func (saved savedSettings) serverList() []string {
	servers := append([]string{}, saved.Servers...)
	if saved.Server != "" && !saved.knows(saved.Server) {
		servers = append(servers, saved.Server)
	}
	return servers
}

func listenOnSavedPort(file *savedFile) func() (net.Listener, error) {
	return func() (net.Listener, error) {
		saved, err := file.read()
		if err != nil {
			return nil, err
		}
		if saved.Port > 0 {
			if listener, err := listenOnPort(saved.Port); err == nil {
				return listener, nil
			}
		}
		listener, err := listenOnPort(0)
		if err != nil {
			return nil, fmt.Errorf("listen on a free port: %w", err)
		}
		port := listener.Addr().(*net.TCPAddr).Port
		if err := file.update(func(saved *savedSettings) { saved.Port = port }); err != nil {
			listener.Close()
			return nil, err
		}
		return listener, nil
	}
}

func listenOnPort(port int) (net.Listener, error) {
	return net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
}

func readSettings(home string) (savedSettings, error) {
	content, err := os.ReadFile(filepath.Join(home, settingsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return savedSettings{}, nil
	}
	if err != nil {
		return savedSettings{}, fmt.Errorf("read desktop settings: %w", err)
	}
	var saved savedSettings
	if err := json.Unmarshal(content, &saved); err != nil {
		log.Printf("desktop settings are unreadable, starting fresh: %v", err)
		return savedSettings{}, nil
	}
	return saved, nil
}

func writeSettings(home string, saved savedSettings) error {
	content, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return fmt.Errorf("encode desktop settings: %w", err)
	}
	path := filepath.Join(home, settingsFile)
	if err := os.WriteFile(path+".new", content, 0o600); err != nil {
		return fmt.Errorf("save desktop settings: %w", err)
	}
	if err := os.Rename(path+".new", path); err != nil {
		return fmt.Errorf("save desktop settings: %w", err)
	}
	return nil
}
