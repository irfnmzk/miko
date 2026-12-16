package push

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

const (
	recordSize     = 4096
	saltSize       = 16
	lastRecordMark = 0x02
)

type subscriberKeys struct {
	publicKey  *ecdh.PublicKey
	authSecret []byte
}

func encrypt(plaintext []byte, subscriber subscriberKeys) ([]byte, error) {
	sender, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("make push sender key: %w", err)
	}
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("make push salt: %w", err)
	}
	return encryptWith(plaintext, subscriber, sender, salt)
}

func encryptWith(plaintext []byte, subscriber subscriberKeys, sender *ecdh.PrivateKey, salt []byte) ([]byte, error) {
	contentKey, nonce, err := deriveContentKeys(subscriber, sender, salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(contentKey)
	if err != nil {
		return nil, fmt.Errorf("start push cipher: %w", err)
	}
	sealer, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("start push cipher: %w", err)
	}
	record := append(append([]byte{}, plaintext...), lastRecordMark)
	body := contentHeader(salt, sender.PublicKey().Bytes())
	return sealer.Seal(body, nonce, record, nil), nil
}

func deriveContentKeys(subscriber subscriberKeys, sender *ecdh.PrivateKey, salt []byte) (contentKey []byte, nonce []byte, err error) {
	sharedSecret, err := sender.ECDH(subscriber.publicKey)
	if err != nil {
		return nil, nil, fmt.Errorf("agree push secret: %w", err)
	}
	keyInfo := "WebPush: info\x00" + string(subscriber.publicKey.Bytes()) + string(sender.PublicKey().Bytes())
	inputKey, err := hkdf.Key(sha256.New, sharedSecret, subscriber.authSecret, keyInfo, 32)
	if err != nil {
		return nil, nil, fmt.Errorf("derive push input key: %w", err)
	}
	contentKey, err = hkdf.Key(sha256.New, inputKey, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, nil, fmt.Errorf("derive push content key: %w", err)
	}
	nonce, err = hkdf.Key(sha256.New, inputKey, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, nil, fmt.Errorf("derive push nonce: %w", err)
	}
	return contentKey, nonce, nil
}

func contentHeader(salt []byte, senderPublicKey []byte) []byte {
	header := append([]byte{}, salt...)
	header = binary.BigEndian.AppendUint32(header, recordSize)
	header = append(header, byte(len(senderPublicKey)))
	return append(header, senderPublicKey...)
}
