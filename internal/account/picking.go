package account

import (
	"math"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func pickAccount(accounts []store.AgentAccount, owners map[string]int, today string) (store.AgentAccount, bool) {
	var best store.AgentAccount
	found := false
	for _, account := range accounts {
		if !canTakeBots(account, today) {
			continue
		}
		if !found || isBetter(account, best, owners) {
			best, found = account, true
		}
	}
	return best, found
}

func isBetter(candidate store.AgentAccount, current store.AgentAccount, owners map[string]int) bool {
	candidateLeft, currentLeft := creditsLeft(candidate), creditsLeft(current)
	if candidateLeft != currentLeft {
		return candidateLeft > currentLeft
	}
	return owners[candidate.ID] < owners[current.ID]
}

func creditsLeft(account store.AgentAccount) float64 {
	if account.Included == 0 {
		return math.Inf(1)
	}
	return account.Included - account.Used
}

func canTakeBots(account store.AgentAccount, today string) bool {
	return statusOf(account, today) == api.AccountReady
}

func canKeepBots(account store.AgentAccount, today string) bool {
	return !account.Reserved && !isOut(account, today)
}

func statusOf(account store.AgentAccount, today string) api.AccountStatus {
	switch {
	case account.Reserved:
		return api.AccountReserved
	case isOut(account, today):
		return api.AccountOut
	case account.Included > 0 && account.Percent >= fullPercent:
		return api.AccountFull
	default:
		return api.AccountReady
	}
}

func isOut(account store.AgentAccount, today string) bool {
	return account.ExhaustedUntil != "" && today < account.ExhaustedUntil
}

func ownerCounts(owners []store.AccountOwner) map[string]int {
	counts := map[string]int{}
	for _, owner := range owners {
		counts[owner.AccountID]++
	}
	return counts
}

func botNames(owners []store.AccountOwner, accountID string) []string {
	names := []string{}
	for _, owner := range owners {
		if owner.AccountID == accountID && owner.Name != "" {
			names = append(names, owner.Name)
		}
	}
	return names
}

func toAPIAccount(account store.AgentAccount, bots []string, today string) api.AgentAccount {
	listed := api.AgentAccount{
		ID:       account.ID,
		Label:    account.Label,
		Email:    account.Email,
		Reserved: account.Reserved,
		Status:   statusOf(account, today),
		Plan:     account.Plan,
		Used:     account.Used,
		Included: account.Included,
		Percent:  account.Percent,
		ResetsOn: account.ResetsOn,
		Problem:  account.Problem,
		Bots:     bots,
	}
	if isOut(account, today) {
		listed.OutUntil = account.ExhaustedUntil
	}
	if !account.CheckedAt.IsZero() {
		listed.CheckedAt = account.CheckedAt.UTC().Format(time.RFC3339Nano)
	}
	return listed
}
