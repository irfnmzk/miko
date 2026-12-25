package account

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/secret"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	fullPercent = 95
	usageEvery  = 30 * time.Minute
	dayLayout   = "2006-01-02"
)

type Options struct {
	Store     *store.Store
	Sealer    *secret.Sealer
	CheckKey  func(ctx context.Context, key string) (string, error)
	ReadUsage func(ctx context.Context, credential harness.Credential) (harness.Usage, error)
	Forget    func(ctx context.Context, accountID string)
	Now       func() time.Time
}

type Service struct {
	options Options
	placing sync.Mutex
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{options: options}
}

func (service *Service) Place(ctx context.Context, ownerID string) (harness.Credential, error) {
	service.placing.Lock()
	defer service.placing.Unlock()
	accounts, err := service.options.Store.AgentAccounts(ctx)
	if err != nil || len(accounts) == 0 {
		return harness.Credential{}, err
	}
	if current, found := service.currentAccount(ctx, ownerID, accounts); found {
		return service.credential(current)
	}
	owners, err := service.options.Store.AccountOwners(ctx)
	if err != nil {
		return harness.Credential{}, err
	}
	chosen, found := pickAccount(accounts, ownerCounts(owners), service.today())
	if !found {
		return harness.Credential{}, problem.New("Every account is out of credits or reserved. Add an account in Settings → Harnesses → Kiro, or wait for the monthly reset.")
	}
	if ownerID != "" {
		if err := service.options.Store.SetAccountOfOwner(ctx, ownerID, chosen.ID); err != nil {
			return harness.Credential{}, err
		}
	}
	return service.credential(chosen)
}

func (service *Service) Find(ctx context.Context, accountID string) (harness.Credential, bool) {
	accounts, err := service.options.Store.AgentAccounts(ctx)
	if err != nil {
		return harness.Credential{}, false
	}
	if accountID == "" {
		return harness.Credential{}, len(accounts) == 0
	}
	for _, account := range accounts {
		if account.ID == accountID && canKeepBots(account, service.today()) {
			credential, err := service.credential(account)
			return credential, err == nil
		}
	}
	return harness.Credential{}, false
}

func (service *Service) Credential(ctx context.Context, accountID string) (harness.Credential, bool) {
	if accountID == "" {
		return harness.Credential{}, true
	}
	account, err := service.options.Store.AgentAccount(ctx, accountID)
	if err != nil {
		return harness.Credential{}, false
	}
	credential, err := service.credential(account)
	return credential, err == nil
}

func (service *Service) MarkOutOfCredits(ctx context.Context, accountID string) {
	account, err := service.options.Store.AgentAccount(ctx, accountID)
	if err != nil {
		return
	}
	until := account.ResetsOn
	if until <= service.today() {
		until = service.options.Now().AddDate(0, 0, 1).Format(dayLayout)
	}
	if err := service.options.Store.SetAgentAccountExhausted(ctx, accountID, until); err != nil {
		log.Print(err)
	}
}

func (service *Service) Add(ctx context.Context, request api.CreateAgentAccountRequest) (api.AgentAccount, error) {
	label, key := strings.TrimSpace(request.Label), strings.TrimSpace(request.Key)
	if label == "" || key == "" {
		return api.AgentAccount{}, problem.New("Give the account a name and paste its API key.")
	}
	accounts, err := service.options.Store.AgentAccounts(ctx)
	if err != nil {
		return api.AgentAccount{}, err
	}
	if err := service.refuseSameKey(accounts, key); err != nil {
		return api.AgentAccount{}, err
	}
	email, err := service.options.CheckKey(ctx, key)
	if err != nil {
		return api.AgentAccount{}, problem.New(err.Error())
	}
	if err := refuseDuplicate(accounts, label, email); err != nil {
		return api.AgentAccount{}, err
	}
	sealed, err := service.options.Sealer.Seal([]byte(key))
	if err != nil {
		return api.AgentAccount{}, err
	}
	account := store.AgentAccount{ID: newID(), Label: label, Email: email, SealedKey: sealed, CreatedAt: service.options.Now()}
	if err := service.options.Store.CreateAgentAccount(ctx, account); err != nil {
		return api.AgentAccount{}, err
	}
	service.refreshAccount(ctx, account)
	return service.one(ctx, account.ID)
}

func (service *Service) Remove(ctx context.Context, accountID string) error {
	if err := service.options.Store.DeleteAgentAccount(ctx, accountID); err != nil {
		return err
	}
	service.options.Forget(ctx, accountID)
	return nil
}

func (service *Service) SetReserved(ctx context.Context, accountID string, reserved bool) (api.AgentAccount, error) {
	if err := service.options.Store.SetAgentAccountReserved(ctx, accountID, reserved); err != nil {
		return api.AgentAccount{}, err
	}
	return service.one(ctx, accountID)
}

func (service *Service) List(ctx context.Context) ([]api.AgentAccount, error) {
	accounts, err := service.options.Store.AgentAccounts(ctx)
	if err != nil {
		return nil, err
	}
	owners, err := service.options.Store.AccountOwners(ctx)
	if err != nil {
		return nil, err
	}
	listed := make([]api.AgentAccount, 0, len(accounts))
	for _, account := range accounts {
		listed = append(listed, toAPIAccount(account, botNames(owners, account.ID), service.today()))
	}
	return listed, nil
}

func (service *Service) Count(ctx context.Context) int {
	accounts, err := service.options.Store.AgentAccounts(ctx)
	if err != nil {
		return 0
	}
	return len(accounts)
}

func (service *Service) Readiness(base func(ctx context.Context) harness.Readiness) func(ctx context.Context) harness.Readiness {
	return func(ctx context.Context) harness.Readiness {
		readiness := base(ctx)
		count := service.Count(ctx)
		if count == 0 || !readiness.Installed {
			return readiness
		}
		readiness.SignedIn = true
		readiness.Account = accountCountText(count)
		return readiness
	}
}

func (service *Service) Refresh(ctx context.Context) {
	accounts, err := service.options.Store.AgentAccounts(ctx)
	if err != nil {
		log.Print(err)
		return
	}
	var waiting sync.WaitGroup
	for _, account := range accounts {
		waiting.Add(1)
		go func() {
			defer waiting.Done()
			service.refreshAccount(ctx, account)
		}()
	}
	waiting.Wait()
}

func (service *Service) WatchUsage(ctx context.Context) {
	service.Refresh(ctx)
	ticker := time.NewTicker(usageEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			service.Refresh(ctx)
		}
	}
}

func (service *Service) refreshAccount(ctx context.Context, account store.AgentAccount) {
	credential, err := service.credential(account)
	if err != nil {
		log.Print(err)
		return
	}
	checked := store.AccountUsage{
		Plan: account.Plan, Used: account.Used, Included: account.Included, Percent: account.Percent,
		ResetsOn: account.ResetsOn, CheckedAt: service.options.Now(),
	}
	read, err := service.options.ReadUsage(ctx, credential)
	if err != nil {
		checked.Problem = err.Error()
	} else {
		checked.Plan, checked.Used, checked.Included, checked.Percent, checked.ResetsOn = read.Plan, read.Used, read.Included, read.Percent, read.ResetsOn
	}
	if err := service.options.Store.SetAgentAccountUsage(ctx, account.ID, checked); err != nil {
		log.Print(err)
	}
}

func (service *Service) currentAccount(ctx context.Context, ownerID string, accounts []store.AgentAccount) (store.AgentAccount, bool) {
	if ownerID == "" {
		return store.AgentAccount{}, false
	}
	accountID, err := service.options.Store.AccountOfOwner(ctx, ownerID)
	if err != nil || accountID == "" {
		return store.AgentAccount{}, false
	}
	for _, account := range accounts {
		if account.ID == accountID && canKeepBots(account, service.today()) {
			return account, true
		}
	}
	return store.AgentAccount{}, false
}

func (service *Service) credential(account store.AgentAccount) (harness.Credential, error) {
	key, err := service.options.Sealer.Open(account.SealedKey)
	if err != nil {
		return harness.Credential{}, fmt.Errorf("open key of account %s: %w", account.Label, err)
	}
	return harness.Credential{AccountID: account.ID, Key: string(key)}, nil
}

func (service *Service) one(ctx context.Context, accountID string) (api.AgentAccount, error) {
	accounts, err := service.List(ctx)
	if err != nil {
		return api.AgentAccount{}, err
	}
	for _, account := range accounts {
		if account.ID == accountID {
			return account, nil
		}
	}
	return api.AgentAccount{}, store.ErrNotFound
}

func (service *Service) today() string {
	return service.options.Now().Format(dayLayout)
}

func (service *Service) refuseSameKey(accounts []store.AgentAccount, key string) error {
	for _, account := range accounts {
		existing, err := service.options.Sealer.Open(account.SealedKey)
		if err != nil {
			return fmt.Errorf("open key of account %s: %w", account.Label, err)
		}
		if subtle.ConstantTimeCompare(existing, []byte(key)) == 1 {
			return problem.New(fmt.Sprintf("This key is already added as %s.", account.Label))
		}
	}
	return nil
}

func refuseDuplicate(accounts []store.AgentAccount, label string, email string) error {
	for _, account := range accounts {
		if strings.EqualFold(account.Label, label) {
			return problem.New(fmt.Sprintf("There is already an account named %s.", account.Label))
		}
		if email != "" && strings.EqualFold(account.Email, email) {
			return problem.New(fmt.Sprintf("This key belongs to %s, which is already added as %s.", email, account.Label))
		}
	}
	return nil
}

func accountCountText(count int) string {
	if count == 1 {
		return "1 account"
	}
	return fmt.Sprintf("%d accounts", count)
}

func newID() string {
	bytes := make([]byte, 6)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
