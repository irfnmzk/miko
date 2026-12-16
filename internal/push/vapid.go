package push

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

const tokenLifetime = 12 * time.Hour

type vapidClaims struct {
	Audience  string `json:"aud"`
	ExpiresAt int64  `json:"exp"`
	Subject   string `json:"sub"`
}

func authorization(key serverKey, endpoint string, subject string, now time.Time) (string, error) {
	audience, err := originOf(endpoint)
	if err != nil {
		return "", err
	}
	token, err := signedToken(key.private, vapidClaims{Audience: audience, ExpiresAt: now.Add(tokenLifetime).Unix(), Subject: subject})
	if err != nil {
		return "", err
	}
	return "vapid t=" + token + ", k=" + key.publicKeyText(), nil
}

func originOf(endpoint string) (string, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return "", fmt.Errorf("push endpoint is not an https address")
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}

func signedToken(private *ecdsa.PrivateKey, claims vapidClaims) (string, error) {
	encodedClaims, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("encode push token: %w", err)
	}
	unsigned := encodeSegment([]byte(`{"typ":"JWT","alg":"ES256"}`)) + "." + encodeSegment(encodedClaims)
	digest := sha256.Sum256([]byte(unsigned))
	r, s, err := ecdsa.Sign(rand.Reader, private, digest[:])
	if err != nil {
		return "", fmt.Errorf("sign push token: %w", err)
	}
	signature := make([]byte, 64)
	r.FillBytes(signature[:32])
	s.FillBytes(signature[32:])
	return unsigned + "." + encodeSegment(signature), nil
}

func encodeSegment(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}
