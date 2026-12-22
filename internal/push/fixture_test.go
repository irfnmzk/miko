package push

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

type delivered struct {
	endpoint string
	urgency  string
	notice   api.PushNotice
}

type liveNotice struct {
	memberID string
	notice   api.PushNotice
}

type device struct {
	endpoint   string
	private    *ecdh.PrivateKey
	authSecret []byte
}

type fixture struct {
	t          *testing.T
	service    *Service
	store      *store.Store
	watching   map[string]bool
	devices    map[string]device
	answer     int
	mutex      sync.Mutex
	deliveries chan delivered
	windows    chan liveNotice
}

type toTestServer struct {
	target *url.URL
	next   http.RoundTripper
}

func (redirect toTestServer) RoundTrip(request *http.Request) (*http.Response, error) {
	moved := request.Clone(request.Context())
	moved.URL.Scheme = redirect.target.Scheme
	moved.URL.Host = redirect.target.Host
	moved.Host = redirect.target.Host
	moved.Header.Set("X-Endpoint", request.URL.String())
	return redirect.next.RoundTrip(moved)
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	database, err := store.Open(filepath.Join(t.TempDir(), "miko.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	test := &fixture{t: t, store: database, watching: map[string]bool{}, devices: map[string]device{}, answer: http.StatusCreated, deliveries: make(chan delivered, 16), windows: make(chan liveNotice, 16)}
	pushService := httptest.NewTLSServer(http.HandlerFunc(test.receive))
	t.Cleanup(pushService.Close)
	target, _ := url.Parse(pushService.URL)
	client := &http.Client{Transport: toTestServer{target: target, next: pushService.Client().Transport}}
	test.service, err = NewService(context.Background(), Options{Store: database, PublicURL: "https://miko.example.com", Watching: test.isWatching, Deliver: test.showInWindows, Client: client})
	if err != nil {
		t.Fatalf("start push: %v", err)
	}
	test.seed()
	return test
}

func (test *fixture) seed() {
	ctx := context.Background()
	now := time.Now()
	for _, id := range []string{"irfan", "rina"} {
		test.store.CreateMember(ctx, store.Member{ID: id, Name: id, Role: store.RoleMember, CreatedAt: now, UpdatedAt: now})
		test.store.CreateAuthSession(ctx, store.AuthSession{ID: id + "-phone", TokenHash: id, MemberID: id, Name: "Phone", CreatedAt: now, LastSeenAt: now})
	}
	test.store.CreateSession(ctx, store.Session{ID: "scout-chat", Location: "bot", BotID: "scout", CreatedAt: now, UpdatedAt: now})
	test.store.CreateBot(ctx, store.Bot{ID: "scout", OwnerID: "irfan", Name: "Scout", SessionID: "scout-chat", CreatedAt: now, UpdatedAt: now})
	test.store.CreateSession(ctx, store.Session{ID: "scout-thread", Location: "bot", BotID: "scout", CreatedAt: now, UpdatedAt: now})
	test.store.CreateThread(ctx, store.Thread{ID: "release-thread", BotID: "scout", SessionID: "scout-thread", TaskID: "release-task", Title: "Release", CreatedAt: now, UpdatedAt: now})
}

func (test *fixture) showInWindows(memberID string, notice api.PushNotice) {
	test.windows <- liveNotice{memberID: memberID, notice: notice}
}

func (test *fixture) subscribe(memberID string) device {
	test.t.Helper()
	private, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		test.t.Fatalf("make device key: %v", err)
	}
	authSecret := make([]byte, 16)
	rand.Read(authSecret)
	phone := device{endpoint: "https://fcm.googleapis.com/fcm/send/" + memberID, private: private, authSecret: authSecret}
	subscription := api.PushSubscription{Endpoint: phone.endpoint, Keys: api.PushSubscriptionKeys{
		P256DH: base64.RawURLEncoding.EncodeToString(private.PublicKey().Bytes()),
		Auth:   base64.RawURLEncoding.EncodeToString(authSecret),
	}}
	if err := test.service.Subscribe(context.Background(), memberID, memberID+"-phone", subscription); err != nil {
		test.t.Fatalf("subscribe %s: %v", memberID, err)
	}
	test.mutex.Lock()
	test.devices[phone.endpoint] = phone
	test.mutex.Unlock()
	return phone
}

func (test *fixture) isWatching(memberID string) bool {
	test.mutex.Lock()
	defer test.mutex.Unlock()
	return test.watching[memberID]
}

func (test *fixture) setAnswer(status int) {
	test.mutex.Lock()
	defer test.mutex.Unlock()
	test.answer = status
}

func (test *fixture) receive(writer http.ResponseWriter, request *http.Request) {
	endpoint := request.Header.Get("X-Endpoint")
	body, _ := io.ReadAll(request.Body)
	test.mutex.Lock()
	phone, known := test.devices[endpoint]
	answer := test.answer
	test.mutex.Unlock()
	writer.WriteHeader(answer)
	if !known || answer != http.StatusCreated {
		return
	}
	notice, err := decrypt(body, phone)
	if err != nil {
		test.t.Errorf("decrypt push: %v", err)
		return
	}
	test.deliveries <- delivered{endpoint: endpoint, urgency: request.Header.Get("Urgency"), notice: notice}
}

func (test *fixture) next() delivered {
	test.t.Helper()
	select {
	case got := <-test.deliveries:
		return got
	case <-time.After(5 * time.Second):
		test.t.Fatal("no push arrived")
		return delivered{}
	}
}

func (test *fixture) expectNothing() {
	test.t.Helper()
	select {
	case got := <-test.deliveries:
		test.t.Fatalf("unexpected push: %+v", got.notice)
	case <-time.After(300 * time.Millisecond):
	}
}

func decrypt(body []byte, phone device) (api.PushNotice, error) {
	salt := body[:16]
	keyLength := int(body[20])
	senderPublic, err := ecdh.P256().NewPublicKey(body[21 : 21+keyLength])
	if err != nil {
		return api.PushNotice{}, err
	}
	shared, err := phone.private.ECDH(senderPublic)
	if err != nil {
		return api.PushNotice{}, err
	}
	keyInfo := "WebPush: info\x00" + string(phone.private.PublicKey().Bytes()) + string(senderPublic.Bytes())
	inputKey, _ := hkdf.Key(sha256.New, shared, phone.authSecret, keyInfo, 32)
	contentKey, _ := hkdf.Key(sha256.New, inputKey, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, inputKey, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(contentKey)
	opener, _ := cipher.NewGCM(block)
	record, err := opener.Open(nil, nonce, body[21+keyLength:], nil)
	if err != nil {
		return api.PushNotice{}, err
	}
	var notice api.PushNotice
	err = json.Unmarshal(record[:len(record)-1], &notice)
	return notice, err
}
