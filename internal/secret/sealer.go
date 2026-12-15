package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const (
	keySize     = 32
	keyFileName = "connections.key"
)

type Sealer struct {
	keyPath string
	mutex   sync.Mutex
	aead    cipher.AEAD
}

func ForHome(home string) *Sealer {
	return &Sealer{keyPath: filepath.Join(home, keyFileName)}
}

func (sealer *Sealer) Seal(plaintext []byte) ([]byte, error) {
	aead, err := sealer.cipher()
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("make nonce: %w", err)
	}
	return aead.Seal(nonce, nonce, plaintext, nil), nil
}

func (sealer *Sealer) Open(ciphertext []byte) ([]byte, error) {
	aead, err := sealer.cipher()
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < aead.NonceSize() {
		return nil, errors.New("open secret: too short")
	}
	nonce, sealed := ciphertext[:aead.NonceSize()], ciphertext[aead.NonceSize():]
	plaintext, err := aead.Open(nil, nonce, sealed, nil)
	if err != nil {
		return nil, fmt.Errorf("open secret: %w", err)
	}
	return plaintext, nil
}

func (sealer *Sealer) cipher() (cipher.AEAD, error) {
	sealer.mutex.Lock()
	defer sealer.mutex.Unlock()
	if sealer.aead != nil {
		return sealer.aead, nil
	}
	key, err := sealer.loadOrCreateKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("make secret cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("make secret cipher: %w", err)
	}
	sealer.aead = aead
	return aead, nil
}

func (sealer *Sealer) loadOrCreateKey() ([]byte, error) {
	key, err := os.ReadFile(sealer.keyPath)
	if err == nil && len(key) == keySize {
		return key, nil
	}
	if err == nil {
		return nil, fmt.Errorf("read secret key %s: wrong size", sealer.keyPath)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read secret key: %w", err)
	}
	key = make([]byte, keySize)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("make secret key: %w", err)
	}
	if err := os.WriteFile(sealer.keyPath, key, 0o600); err != nil {
		return nil, fmt.Errorf("save secret key: %w", err)
	}
	return key, nil
}
