package vault

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	totpStep   = 30
	totpDigits = 6
)

func totpCode(seed string, at time.Time) (string, error) {
	key, err := totpSeed(seed)
	if err != nil {
		return "", err
	}
	return hotp(key, uint64(at.Unix()/totpStep)), nil
}

func hotp(key []byte, counter uint64) string {
	message := make([]byte, 8)
	binary.BigEndian.PutUint64(message, counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(message)
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1000000)
}

func totpSeed(seed string) ([]byte, error) {
	seed = strings.TrimSpace(seed)
	if strings.HasPrefix(seed, "otpauth://") {
		parsed, err := url.Parse(seed)
		if err != nil {
			return nil, fmt.Errorf("read otpauth link: %w", err)
		}
		seed = parsed.Query().Get("secret")
	}
	cleaned := strings.ToUpper(strings.NewReplacer(" ", "", "-", "", "=", "").Replace(seed))
	if cleaned == "" {
		return nil, errors.New("the totp seed is empty")
	}
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(cleaned)
	if err != nil {
		return nil, fmt.Errorf("read totp seed: %w", err)
	}
	return key, nil
}
