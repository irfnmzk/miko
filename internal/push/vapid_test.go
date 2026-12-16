package push

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"strings"
	"testing"
	"time"
)

func TestTheAuthorizationIsASignedTokenForThePushServiceOrigin(t *testing.T) {
	test := newFixture(t)
	key := test.service.sender.key
	now := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)

	header, err := authorization(key, "https://web.push.apple.com/QGuQyavXutnMH", "https://miko.example.com", now)
	if err != nil {
		t.Fatalf("authorization: %v", err)
	}

	token, publicKey, found := strings.Cut(strings.TrimPrefix(header, "vapid t="), ", k=")
	if !found || publicKey != key.publicKeyText() {
		t.Fatalf("header = %s", header)
	}
	parts := strings.Split(token, ".")
	claimsJSON, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var claims vapidClaims
	json.Unmarshal(claimsJSON, &claims)
	if claims.Audience != "https://web.push.apple.com" || claims.Subject != "https://miko.example.com" || claims.ExpiresAt != now.Add(12*time.Hour).Unix() {
		t.Fatalf("claims = %+v", claims)
	}
	signature, _ := base64.RawURLEncoding.DecodeString(parts[2])
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	r := new(big.Int).SetBytes(signature[:32])
	s := new(big.Int).SetBytes(signature[32:])
	if !ecdsa.Verify(&key.private.PublicKey, digest[:], r, s) {
		t.Fatal("the token signature does not verify")
	}
}
