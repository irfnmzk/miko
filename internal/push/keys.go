package push

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

type serverKey struct {
	private   *ecdsa.PrivateKey
	publicRaw []byte
}

func loadServerKey(ctx context.Context, database *store.Store, now time.Time) (serverKey, error) {
	encoded, err := database.PushPrivateKey(ctx)
	if errors.Is(err, store.ErrNotFound) {
		encoded, err = makeServerKey(ctx, database, now)
	}
	if err != nil {
		return serverKey{}, err
	}
	return parseServerKey(encoded)
}

func makeServerKey(ctx context.Context, database *store.Store, now time.Time) ([]byte, error) {
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("make push key: %w", err)
	}
	encoded, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		return nil, fmt.Errorf("encode push key: %w", err)
	}
	return database.KeepPushPrivateKey(ctx, encoded, now)
}

func parseServerKey(encoded []byte) (serverKey, error) {
	parsed, err := x509.ParsePKCS8PrivateKey(encoded)
	if err != nil {
		return serverKey{}, fmt.Errorf("parse push key: %w", err)
	}
	private, isECDSA := parsed.(*ecdsa.PrivateKey)
	if !isECDSA {
		return serverKey{}, errors.New("parse push key: not an ECDSA key")
	}
	exchange, err := private.ECDH()
	if err != nil {
		return serverKey{}, fmt.Errorf("read push public key: %w", err)
	}
	return serverKey{private: private, publicRaw: exchange.PublicKey().Bytes()}, nil
}

func (key serverKey) publicKeyText() string {
	return base64.RawURLEncoding.EncodeToString(key.publicRaw)
}
