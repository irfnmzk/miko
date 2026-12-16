package auth

import (
	"context"
	"testing"

	"github.com/irfnmzk/miko/internal/store"
)

func memberOf(t *testing.T, service *Service, token string) store.Member {
	t.Helper()
	signedIn, found := service.SessionOf(context.Background(), token)
	if !found {
		t.Fatal("expected the token to be signed in")
	}
	person, err := service.options.Store.Member(context.Background(), signedIn.MemberID)
	if err != nil {
		t.Fatalf("read member: %v", err)
	}
	return person
}

func TestTheFirstPairingMakesTheWorkspaceOwner(t *testing.T) {
	service, _ := newService(t)

	owner := memberOf(t, service, pair(t, service))

	if !owner.IsOwner() || owner.Name != "" {
		t.Fatalf("expected a nameless owner, got %+v", owner)
	}
}

func TestLaterServerLinksSignTheOwnerInOnAnotherDevice(t *testing.T) {
	service, _ := newService(t)
	first := memberOf(t, service, pair(t, service))

	second := memberOf(t, service, pair(t, service))

	if second.ID != first.ID {
		t.Fatalf("expected the same owner, got %s and %s", first.ID, second.ID)
	}
}

func TestAnInviteMakesANewMember(t *testing.T) {
	service, _ := newService(t)
	ctx := context.Background()
	owner := memberOf(t, service, pair(t, service))
	code, _, _ := service.NewInvite(ctx)

	token, err := service.Pair(ctx, code, "Rina's laptop")
	if err != nil {
		t.Fatalf("pair: %v", err)
	}

	invited := memberOf(t, service, token)
	if invited.ID == owner.ID || invited.IsOwner() || invited.BotLimit != store.DefaultMemberLimits.BotLimit {
		t.Fatalf("expected a new member with default limits, got %+v", invited)
	}
}

func TestADeviceCodeSignsInThatMember(t *testing.T) {
	service, _ := newService(t)
	ctx := context.Background()
	pair(t, service)
	invite, _, _ := service.NewInvite(ctx)
	firstToken, _ := service.Pair(ctx, invite, "Laptop")
	invited := memberOf(t, service, firstToken)
	code, _, _ := service.NewDeviceCode(ctx, invited.ID)

	token, err := service.Pair(ctx, code, "Phone")
	if err != nil {
		t.Fatalf("pair: %v", err)
	}

	if memberOf(t, service, token).ID != invited.ID {
		t.Fatal("expected the phone to belong to the invited member")
	}
	devices, _ := service.Sessions(ctx, invited.ID)
	if len(devices) != 2 {
		t.Fatalf("expected two devices for the member, got %d", len(devices))
	}
}
