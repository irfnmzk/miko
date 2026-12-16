package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type State struct {
	Folder string
}

func (state State) HostKeyPath() string {
	return filepath.Join(state.Folder, "host.key")
}

func (state State) linkPath() string {
	return filepath.Join(state.Folder, "link.json")
}

func (state State) Prepare() error {
	if err := os.MkdirAll(state.Folder, 0o700); err != nil {
		return fmt.Errorf("make agent folder: %w", err)
	}
	return nil
}

func (state State) ReadLink() (Link, bool, error) {
	content, err := os.ReadFile(state.linkPath())
	if errors.Is(err, fs.ErrNotExist) {
		return Link{}, false, nil
	}
	if err != nil {
		return Link{}, false, fmt.Errorf("read link: %w", err)
	}
	var link Link
	if err := json.Unmarshal(content, &link); err != nil {
		return Link{}, false, fmt.Errorf("read link: %w", err)
	}
	return link, true, nil
}

func (state State) SaveLink(link Link) error {
	content, err := json.Marshal(link)
	if err != nil {
		return fmt.Errorf("encode link: %w", err)
	}
	if err := os.WriteFile(state.linkPath(), content, 0o600); err != nil {
		return fmt.Errorf("save link: %w", err)
	}
	return nil
}

func (state State) ForgetLink() error {
	if err := os.Remove(state.linkPath()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("forget link: %w", err)
	}
	return nil
}
