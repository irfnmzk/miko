package desktop

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strconv"
)

const settingsFile = "desktop.json"

type savedSettings struct {
	Port   int          `json:"port"`
	Mode   string       `json:"mode,omitempty"`
	Server string       `json:"server,omitempty"`
	Device *savedDevice `json:"device,omitempty"`
}

type savedDevice struct {
	Server     string `json:"server"`
	ComputerID string `json:"computerId"`
	Token      string `json:"token"`
	ServerKey  string `json:"serverKey"`
}

func ListenOnSavedPort(home string) func() (net.Listener, error) {
	return func() (net.Listener, error) {
		saved, err := readSettings(home)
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
		saved.Port = listener.Addr().(*net.TCPAddr).Port
		if err := writeSettings(home, saved); err != nil {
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
		return savedSettings{}, nil
	}
	return saved, nil
}

func writeSettings(home string, saved savedSettings) error {
	content, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return fmt.Errorf("encode desktop settings: %w", err)
	}
	if err := os.WriteFile(filepath.Join(home, settingsFile), content, 0o600); err != nil {
		return fmt.Errorf("save desktop settings: %w", err)
	}
	return nil
}
