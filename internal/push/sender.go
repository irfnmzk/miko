package push

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/store"
)

var errSubscriptionGone = errors.New("push subscription is gone")

const (
	timeToLive        = 24 * time.Hour
	responseReadLimit = 4096
)

type sender struct {
	key     serverKey
	subject string
	client  *http.Client
	now     func() time.Time
}

func (sender sender) send(ctx context.Context, subscription store.PushSubscription, payload []byte, urgent bool) error {
	subscriber, err := keysOf(subscription)
	if err != nil {
		return err
	}
	body, err := encrypt(payload, subscriber)
	if err != nil {
		return err
	}
	request, err := sender.request(ctx, subscription.Endpoint, body, urgent)
	if err != nil {
		return err
	}
	response, err := sender.client.Do(request)
	if err != nil {
		return fmt.Errorf("send push: %w", withoutAddress(err))
	}
	defer response.Body.Close()
	io.Copy(io.Discard, io.LimitReader(response.Body, responseReadLimit))
	return outcomeOf(response.StatusCode)
}

func (sender sender) request(ctx context.Context, endpoint string, body []byte, urgent bool) (*http.Request, error) {
	authorizationHeader, err := authorization(sender.key, endpoint, sender.subject, sender.now())
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("make push request: %w", err)
	}
	request.Header.Set("Authorization", authorizationHeader)
	request.Header.Set("Content-Encoding", "aes128gcm")
	request.Header.Set("Content-Type", "application/octet-stream")
	request.Header.Set("TTL", strconv.Itoa(int(timeToLive.Seconds())))
	request.Header.Set("Urgency", urgencyOf(urgent))
	return request, nil
}

func urgencyOf(urgent bool) string {
	if urgent {
		return "high"
	}
	return "normal"
}

func outcomeOf(status int) error {
	if status == http.StatusNotFound || status == http.StatusGone {
		return errSubscriptionGone
	}
	if status < 200 || status > 299 {
		return fmt.Errorf("push service answered %d", status)
	}
	return nil
}

func keysOf(subscription store.PushSubscription) (subscriberKeys, error) {
	rawPublic, err := decodeKeyText(subscription.P256DH)
	if err != nil {
		return subscriberKeys{}, fmt.Errorf("read push subscription key: %w", err)
	}
	publicKey, err := ecdh.P256().NewPublicKey(rawPublic)
	if err != nil {
		return subscriberKeys{}, fmt.Errorf("read push subscription key: %w", err)
	}
	authSecret, err := decodeKeyText(subscription.Auth)
	if err != nil || len(authSecret) != 16 {
		return subscriberKeys{}, errors.New("read push subscription secret: not 16 bytes")
	}
	return subscriberKeys{publicKey: publicKey, authSecret: authSecret}, nil
}

func decodeKeyText(text string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(text, "="))
}

func withoutAddress(err error) error {
	var requestError *url.Error
	if errors.As(err, &requestError) {
		return requestError.Err
	}
	return err
}
