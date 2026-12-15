package connection

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"sync"
)

const keySize = 32

type sealer struct {
	keyPath string
	mutex   sync.Mutex
	aead    cipher.AEAD
}

func newSealer(keyPath string) *sealer {
	return &sealer{keyPath: keyPath}
}

func (sealer *sealer) seal(plaintext []byte) ([]byte, error) {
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

func (sealer *sealer) open(ciphertext []byte) ([]byte, error) {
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

func (sealer *sealer) cipher() (cipher.AEAD, error) {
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

func (sealer *sealer) loadOrCreateKey() ([]byte, error) {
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
