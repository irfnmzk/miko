package fleet

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"
)

const keyComment = "miko"

func (service *Service) keyPath() string {
	return filepath.Join(service.options.Home, "ssh", "id_ed25519")
}

func (service *Service) signer() (ssh.Signer, error) {
	content, err := os.ReadFile(service.keyPath())
	if errors.Is(err, os.ErrNotExist) {
		content, err = service.createKey()
	}
	if err != nil {
		return nil, fmt.Errorf("read miko's ssh key: %w", err)
	}
	signer, err := ssh.ParsePrivateKey(content)
	if err != nil {
		return nil, fmt.Errorf("read miko's ssh key: %w", err)
	}
	return signer, nil
}

func (service *Service) createKey() ([]byte, error) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("make ssh key: %w", err)
	}
	block, err := ssh.MarshalPrivateKey(private, keyComment)
	if err != nil {
		return nil, fmt.Errorf("encode ssh key: %w", err)
	}
	content := pem.EncodeToMemory(block)
	if err := os.MkdirAll(filepath.Dir(service.keyPath()), 0o700); err != nil {
		return nil, fmt.Errorf("make ssh folder: %w", err)
	}
	if err := os.WriteFile(service.keyPath(), content, 0o600); err != nil {
		return nil, fmt.Errorf("save ssh key: %w", err)
	}
	return content, nil
}

func (service *Service) publicKey() (string, error) {
	signer, err := service.signer()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey()))) + " " + keyComment, nil
}

func fingerprint(hostKey string) string {
	key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(hostKey))
	if err != nil {
		return ""
	}
	return ssh.FingerprintSHA256(key)
}
