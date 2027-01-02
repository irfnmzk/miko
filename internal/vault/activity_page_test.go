package vault

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/store"
)

func TestVaultActivityPagesKeepNewestFirstWithoutDuplicates(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "value"))
	secret, err := test.store.SecretByName(context.Background(), "ada", "github")
	if err != nil {
		t.Fatalf("read secret: %v", err)
	}
	moment := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	for index := range 24 {
		if err := test.store.AddSecretUse(context.Background(), store.SecretUse{
			ID:         fmt.Sprintf("use-%02d", index),
			OwnerID:    "ada",
			SecretID:   secret.ID,
			SecretName: secret.Name,
			BotID:      "writer",
			Kind:       string(api.SecretUseEnv),
			Approval:   string(api.SecretApproved),
			CreatedAt:  moment.Add(time.Duration(index) * time.Second),
		}); err != nil {
			t.Fatalf("add secret use %d: %v", index, err)
		}
	}

	first, err := test.service.VaultPage(ada, 5)
	if err != nil {
		t.Fatalf("first activity page: %v", err)
	}
	if len(first.Activity) != 5 || !first.HasOlderActivity {
		t.Fatalf("unexpected first page: %+v", first)
	}
	if first.Activity[0].ID != "use-23" || first.Activity[4].ID != "use-19" {
		t.Fatalf("unexpected first page order: %+v", first.Activity)
	}

	second, err := test.service.ActivityPage(ada, first.Activity[4].ID, 10)
	if err != nil {
		t.Fatalf("second activity page: %v", err)
	}
	if len(second.Activity) != 10 || !second.HasOlderActivity {
		t.Fatalf("unexpected second page: %+v", second)
	}
	if second.Activity[0].ID != "use-18" || second.Activity[9].ID != "use-09" {
		t.Fatalf("unexpected second page order: %+v", second.Activity)
	}

	third, err := test.service.ActivityPage(ada, second.Activity[9].ID, 10)
	if err != nil {
		t.Fatalf("third activity page: %v", err)
	}
	if len(third.Activity) != 9 || third.HasOlderActivity {
		t.Fatalf("unexpected third page: %+v", third)
	}
	if third.Activity[0].ID != "use-08" || third.Activity[8].ID != "use-00" {
		t.Fatalf("unexpected third page order: %+v", third.Activity)
	}
}

func TestVaultActivityPageDoesNotAcceptAnotherMembersCursor(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	bo := addMember(t, test, "bo")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "value"))
	secret, err := test.store.SecretByName(context.Background(), "ada", "github")
	if err != nil {
		t.Fatalf("read secret: %v", err)
	}
	if err := test.store.AddSecretUse(context.Background(), store.SecretUse{
		ID:         "ada-use",
		OwnerID:    "ada",
		SecretID:   secret.ID,
		SecretName: secret.Name,
		BotID:      "writer",
		Kind:       string(api.SecretUseEnv),
		Approval:   string(api.SecretApproved),
		CreatedAt:  time.Now(),
	}); err != nil {
		t.Fatalf("add secret use: %v", err)
	}

	if _, err := test.service.ActivityPage(bo, "ada-use", 10); err == nil {
		t.Fatal("expected another member cursor to be rejected")
	}
}

func TestVaultActivityPageDoesNotAdvertiseOlderActivityAtFiveEntries(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "value"))
	secret, err := test.store.SecretByName(context.Background(), "ada", "github")
	if err != nil {
		t.Fatalf("read secret: %v", err)
	}
	for index := range 5 {
		if err := test.store.AddSecretUse(context.Background(), store.SecretUse{
			ID:         fmt.Sprintf("use-%d", index),
			OwnerID:    "ada",
			SecretID:   secret.ID,
			SecretName: secret.Name,
			BotID:      "writer",
			Kind:       string(api.SecretUseEnv),
			Approval:   string(api.SecretApproved),
			CreatedAt:  time.Unix(int64(index), 0),
		}); err != nil {
			t.Fatalf("add secret use %d: %v", index, err)
		}
	}

	vault, err := test.service.VaultPage(ada, 5)
	if err != nil {
		t.Fatalf("vault page: %v", err)
	}
	if len(vault.Activity) != 5 || vault.HasOlderActivity {
		t.Fatalf("expected exactly five entries with no older page, got %+v", vault)
	}
}
