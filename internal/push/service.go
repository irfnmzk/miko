package push

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	sendTimeout     = 30 * time.Second
	fallbackSubject = "https://github.com/irfnmzk/miko"
)

type Options struct {
	Store     *store.Store
	PublicURL string
	Watching  func(memberID string) bool
	Deliver   func(memberID string, notice api.PushNotice)
	Client    *http.Client
	Now       func() time.Time
}

type Service struct {
	store    *store.Store
	sender   sender
	watching func(memberID string) bool
	deliver  func(memberID string, notice api.PushNotice)
	cards    *cardTimes
}

type cardTimes struct {
	mutex  sync.Mutex
	raised map[string]time.Time
}

type notice struct {
	content api.PushNotice
	urgent  bool
}

func NewService(ctx context.Context, options Options) (*Service, error) {
	if options.Now == nil {
		options.Now = time.Now
	}
	if options.Client == nil {
		options.Client = &http.Client{Timeout: sendTimeout}
	}
	if options.Watching == nil {
		options.Watching = func(string) bool { return false }
	}
	if options.Deliver == nil {
		options.Deliver = func(string, api.PushNotice) {}
	}
	key, err := loadServerKey(ctx, options.Store, options.Now())
	if err != nil {
		return nil, err
	}
	return &Service{
		store:    options.Store,
		sender:   sender{key: key, subject: subjectFor(options.PublicURL), client: options.Client, now: options.Now},
		watching: options.Watching,
		deliver:  options.Deliver,
		cards:    &cardTimes{raised: map[string]time.Time{}},
	}, nil
}

func subjectFor(publicURL string) string {
	if _, err := originOf(publicURL); err != nil {
		return fallbackSubject
	}
	return publicURL
}

func (service *Service) PublicKey() api.PushKey {
	return api.PushKey{PublicKey: service.sender.key.publicKeyText()}
}

func (service *Service) Subscribe(ctx context.Context, memberID string, authSessionID string, subscription api.PushSubscription) error {
	record := store.PushSubscription{
		Endpoint:      subscription.Endpoint,
		AuthSessionID: authSessionID,
		MemberID:      memberID,
		P256DH:        subscription.Keys.P256DH,
		Auth:          subscription.Keys.Auth,
		CreatedAt:     service.sender.now(),
	}
	if !isPushServiceEndpoint(record.Endpoint) {
		return problem.New("This browser gave a push address miko can't use.")
	}
	if _, err := keysOf(record); err != nil {
		return problem.New("This browser gave push keys miko can't use.")
	}
	return service.store.SavePushSubscription(ctx, record)
}

func (service *Service) Unsubscribe(ctx context.Context, memberID string, endpoint string) error {
	return service.store.DeleteMemberPushSubscription(ctx, memberID, endpoint)
}

func (service *Service) SendTest(ctx context.Context, memberID string) (api.PushTestResult, error) {
	test := notice{content: api.PushNotice{Title: "miko", Body: "Notifications work on this device.", URL: "/", Tag: "test"}, urgent: true}
	sent, err := service.sendToMember(ctx, memberID, test)
	if sent > 0 {
		return api.PushTestResult{Sent: sent}, nil
	}
	if err != nil {
		log.Printf("push test to member %s: %v", memberID, err)
		return api.PushTestResult{}, problem.New("The push service didn't take the test notification. Turn notifications off and on again, then retry.")
	}
	return api.PushTestResult{}, problem.New("No device gets notifications yet. Turn them on first.")
}

func (service *Service) notify(memberIDs []string, message notice) {
	for _, memberID := range memberIDs {
		if service.watching(memberID) {
			continue
		}
		service.deliver(memberID, message.content)
		go service.sendInBackground(memberID, message)
	}
}

func (service *Service) sendInBackground(memberID string, message notice) {
	ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
	defer cancel()
	if _, err := service.sendToMember(ctx, memberID, message); err != nil {
		log.Printf("push to member %s: %v", memberID, err)
	}
}

func (service *Service) sendToMember(ctx context.Context, memberID string, message notice) (int, error) {
	subscriptions, err := service.store.PushSubscriptionsOf(ctx, memberID)
	if err != nil {
		return 0, err
	}
	payload, err := json.Marshal(message.content)
	if err != nil {
		return 0, fmt.Errorf("encode push notice: %w", err)
	}
	sent := 0
	var failures []error
	for _, subscription := range subscriptions {
		err := service.sender.send(ctx, subscription, payload, message.urgent)
		if errors.Is(err, errSubscriptionGone) {
			service.store.DeletePushSubscription(ctx, subscription.Endpoint)
			continue
		}
		if err != nil {
			failures = append(failures, err)
			continue
		}
		sent++
	}
	return sent, errors.Join(failures...)
}
