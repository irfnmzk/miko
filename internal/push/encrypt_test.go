package push

import (
	"crypto/ecdh"
	"encoding/base64"
	"testing"
)

func decodeBase64URL(t *testing.T, text string) []byte {
	t.Helper()
	decoded, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		t.Fatalf("decode %q: %v", text, err)
	}
	return decoded
}

func TestEncryptionMatchesTheExampleInRFC8291(t *testing.T) {
	subscriberPublic, err := ecdh.P256().NewPublicKey(decodeBase64URL(t, "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"))
	if err != nil {
		t.Fatalf("subscriber key: %v", err)
	}
	sender, err := ecdh.P256().NewPrivateKey(decodeBase64URL(t, "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatalf("sender key: %v", err)
	}
	subscriber := subscriberKeys{publicKey: subscriberPublic, authSecret: decodeBase64URL(t, "BTBZMqHH6r4Tts7J_aSIgg")}
	salt := decodeBase64URL(t, "DGv6ra1nlYgDCS1FRnbzlw")

	body, err := encryptWith([]byte("When I grow up, I want to be a watermelon"), subscriber, sender, salt)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}

	want := "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if got := base64.RawURLEncoding.EncodeToString(body); got != want {
		t.Fatalf("body = %s, want %s", got, want)
	}
}
