package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	PairingLifetime = 10 * time.Minute
	IdleLimit       = 90 * 24 * time.Hour
	touchEvery      = time.Hour
	maxNameLength   = 60
	defaultName     = "Browser"
)

var errAppOnly = problem.New("This link is for the miko app. Scan it with the app on your phone.")

var errWrongCode = problem.New("This pairing link was used already or has expired. Run miko pair on the server for a new one, or make one in Settings → Devices on a signed-in device.")

type Options struct {
	Store *store.Store
	Now   func() time.Time
}

type Service struct {
	options  Options
	mutex    sync.Mutex
	live     map[string]map[int]context.CancelFunc
	nextHold int
	failures []time.Time
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{options: options, live: map[string]map[int]context.CancelFunc{}}
}

func (service *Service) NewPairingCode(ctx context.Context) (string, time.Time, error) {
	owner, err := service.options.Store.WorkspaceOwner(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return service.newCode(ctx, store.PairingCode{Role: store.RoleOwner})
	}
	if err != nil {
		return "", time.Time{}, err
	}
	return service.NewDeviceCode(ctx, owner.ID)
}

func (service *Service) NewInvite(ctx context.Context) (string, time.Time, error) {
	return service.newCode(ctx, store.PairingCode{Role: store.RoleMember})
}

func (service *Service) NewDeviceCode(ctx context.Context, memberID string) (string, time.Time, error) {
	return service.newCode(ctx, store.PairingCode{MemberID: memberID})
}

func (service *Service) NewAppCode(ctx context.Context, memberID string) (string, time.Time, error) {
	return service.newCode(ctx, store.PairingCode{MemberID: memberID, AppOnly: true})
}

func (service *Service) newCode(ctx context.Context, code store.PairingCode) (string, time.Time, error) {
	text, err := randomText(20)
	if err != nil {
		return "", time.Time{}, err
	}
	code.CodeHash = hash(text)
	code.ExpiresAt = service.options.Now().Add(PairingLifetime)
	if err := service.options.Store.CreatePairingCode(ctx, code); err != nil {
		return "", time.Time{}, err
	}
	return text, code.ExpiresAt, nil
}

func (service *Service) Pair(ctx context.Context, code string, name string) (string, error) {
	return service.pair(ctx, code, name, false)
}

func (service *Service) PairFromApp(ctx context.Context, code string, name string) (string, error) {
	return service.pair(ctx, code, name, true)
}

func (service *Service) pair(ctx context.Context, code string, name string, fromApp bool) (string, error) {
	if service.tooManyFailures() {
		return "", problem.New("Too many wrong pairing codes. Wait a minute and try again.")
	}
	taken, found, err := service.options.Store.TakePairingCode(ctx, hash(strings.TrimSpace(code)), service.options.Now())
	if err != nil {
		return "", err
	}
	if !found {
		service.noteFailure()
		return "", errWrongCode
	}
	if taken.AppOnly && !fromApp {
		return "", errAppOnly
	}
	memberID, err := service.memberFor(ctx, taken)
	if err != nil {
		return "", err
	}
	return service.startSession(ctx, memberID, name)
}

func (service *Service) memberFor(ctx context.Context, code store.PairingCode) (string, error) {
	if code.MemberID != "" {
		member, err := service.options.Store.Member(ctx, code.MemberID)
		if err != nil || member.Removed() {
			return "", errWrongCode
		}
		return member.ID, nil
	}
	if code.Role == store.RoleOwner {
		if owner, err := service.options.Store.WorkspaceOwner(ctx); err == nil {
			return owner.ID, nil
		}
	}
	return service.newMember(ctx, code.Role)
}

func (service *Service) newMember(ctx context.Context, role string) (string, error) {
	id, err := randomText(9)
	if err != nil {
		return "", err
	}
	now := service.options.Now()
	limits := store.DefaultMemberLimits
	member := store.Member{
		ID:             id,
		Role:           role,
		BotLimit:       limits.BotLimit,
		CPULimit:       limits.CPULimit,
		MemoryLimitMB:  limits.MemoryLimitMB,
		ComputerLimit:  limits.ComputerLimit,
		StorageLimitMB: limits.StorageLimitMB,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := service.options.Store.CreateMember(ctx, member); err != nil {
		return "", err
	}
	return id, nil
}

func (service *Service) startSession(ctx context.Context, memberID string, name string) (string, error) {
	token, err := randomText(32)
	if err != nil {
		return "", err
	}
	id, err := randomText(9)
	if err != nil {
		return "", err
	}
	now := service.options.Now()
	session := store.AuthSession{ID: id, TokenHash: hash(token), MemberID: memberID, Name: cleanName(name), CreatedAt: now, LastSeenAt: now}
	if err := service.options.Store.CreateAuthSession(ctx, session); err != nil {
		return "", err
	}
	return token, nil
}

func (service *Service) SessionOf(ctx context.Context, token string) (store.AuthSession, bool) {
	if token == "" {
		return store.AuthSession{}, false
	}
	session, err := service.options.Store.AuthSessionByToken(ctx, hash(token))
	if err != nil {
		return store.AuthSession{}, false
	}
	now := service.options.Now()
	if now.Sub(session.LastSeenAt) > IdleLimit {
		service.options.Store.DeleteAuthSession(ctx, session.ID)
		return store.AuthSession{}, false
	}
	if now.Sub(session.LastSeenAt) > touchEvery {
		service.options.Store.TouchAuthSession(ctx, session.ID, now)
		session.LastSeenAt = now
	}
	return session, true
}

func (service *Service) Sessions(ctx context.Context, memberID string) ([]store.AuthSession, error) {
	return service.options.Store.AuthSessionsOf(ctx, memberID)
}

func (service *Service) Session(ctx context.Context, sessionID string) (store.AuthSession, error) {
	return service.options.Store.AuthSession(ctx, sessionID)
}

func (service *Service) HasSessions(ctx context.Context) bool {
	count, err := service.options.Store.CountAuthSessions(ctx)
	return err != nil || count > 0
}

func (service *Service) Revoke(ctx context.Context, sessionID string) error {
	if err := service.options.Store.DeleteAuthSession(ctx, sessionID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return store.ErrNotFound
		}
		return err
	}
	service.endLiveRequests(sessionID)
	return nil
}

func (service *Service) EndMemberSessions(sessionIDs []string) {
	for _, sessionID := range sessionIDs {
		service.endLiveRequests(sessionID)
	}
}

func (service *Service) Hold(sessionID string, cancel context.CancelFunc) func() {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.nextHold++
	hold := service.nextHold
	if service.live[sessionID] == nil {
		service.live[sessionID] = map[int]context.CancelFunc{}
	}
	service.live[sessionID][hold] = cancel
	return func() {
		service.mutex.Lock()
		defer service.mutex.Unlock()
		delete(service.live[sessionID], hold)
		if len(service.live[sessionID]) == 0 {
			delete(service.live, sessionID)
		}
	}
}

func (service *Service) endLiveRequests(sessionID string) {
	service.mutex.Lock()
	cancels := service.live[sessionID]
	delete(service.live, sessionID)
	service.mutex.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
}

func cleanName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return defaultName
	}
	if runes := []rune(name); len(runes) > maxNameLength {
		return string(runes[:maxNameLength])
	}
	return name
}

func randomText(size int) (string, error) {
	random := make([]byte, size)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(random), nil
}

func hash(secret string) string {
	digest := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(digest[:])
}
