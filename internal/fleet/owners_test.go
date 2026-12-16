package fleet

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/store"
)

func (test fixture) addMember(t *testing.T, id string, role string) context.Context {
	t.Helper()
	now := time.Now()
	limits := store.DefaultMemberLimits
	person := store.Member{ID: id, Name: id, Role: role, BotLimit: limits.BotLimit, CPULimit: limits.CPULimit,
		MemoryLimitMB: limits.MemoryLimitMB, ComputerLimit: limits.ComputerLimit, StorageLimitMB: limits.StorageLimitMB, CreatedAt: now, UpdatedAt: now}
	if err := test.store.CreateMember(context.Background(), person); err != nil {
		t.Fatalf("create member: %v", err)
	}
	return member.WithCurrent(context.Background(), person)
}

func TestAMemberCannotGoOverTheirComputerQuota(t *testing.T) {
	script, _ := loggingRuntime(t)
	test := newFixture(t, script)
	test.sizeLocal(t, 32, 65536)
	test.addMember(t, "rina", store.RoleMember)

	_, tooBig := test.service.CheckNewComputer(context.Background(), NewComputer{OwnerID: "rina", Name: "big", MachineID: store.LocalMachineID, CPUs: 4, MemoryMB: 2048})
	_, err := test.service.CreateComputer(context.Background(), NewComputer{OwnerID: "rina", Name: "first", MachineID: store.LocalMachineID, CPUs: 2, MemoryMB: 4096}, func(string) {})
	_, second := test.service.CheckNewComputer(context.Background(), NewComputer{OwnerID: "rina", Name: "second", MachineID: store.LocalMachineID, CPUs: 0.5, MemoryMB: 512})

	if tooBig == nil || !strings.Contains(tooBig.Error(), "2 CPUs") {
		t.Fatalf("expected the CPU limit to refuse 4 CPUs, got %v", tooBig)
	}
	if err != nil {
		t.Fatalf("expected the first computer within the quota, got %v", err)
	}
	if second == nil || !strings.Contains(second.Error(), "1 computer.") {
		t.Fatalf("expected the computer limit to refuse a second one, got %v", second)
	}
}

func TestTheWorkspaceOwnerHasNoComputerQuota(t *testing.T) {
	test := newFixture(t, "docker")
	test.sizeLocal(t, 32, 65536)
	test.addMember(t, "irfan", store.RoleOwner)

	_, err := test.service.CheckNewComputer(context.Background(), NewComputer{OwnerID: "irfan", Name: "big", MachineID: store.LocalMachineID, CPUs: 8, MemoryMB: 16384})

	if err != nil {
		t.Fatalf("expected no quota for the owner, got %v", err)
	}
}

func TestAMemberSeesOnlyTheirOwnComputers(t *testing.T) {
	script, _ := loggingRuntime(t)
	test := newFixture(t, script)
	test.sizeLocal(t, 32, 65536)
	owner := test.addMember(t, "irfan", store.RoleOwner)
	rina := test.addMember(t, "rina", store.RoleMember)
	test.service.CreateComputer(context.Background(), NewComputer{OwnerID: "rina", Name: "rinas", MachineID: store.LocalMachineID, CPUs: 1, MemoryMB: 1024}, func(string) {})
	test.service.CreateComputer(context.Background(), NewComputer{OwnerID: "irfan", Name: "irfans", MachineID: store.LocalMachineID, CPUs: 1, MemoryMB: 1024}, func(string) {})

	asRina, _ := test.service.Computers(rina)
	asOwner, _ := test.service.Computers(owner)

	if len(asRina) != 1 || asRina[0].Name != "rinas" {
		t.Fatalf("expected only Rina's computer, got %+v", asRina)
	}
	if len(asOwner) < 2 {
		t.Fatalf("expected the owner to see every computer, got %+v", asOwner)
	}
	if err := test.service.DeleteComputer(rina, asOwner[len(asOwner)-1].ID); err == nil && asOwner[len(asOwner)-1].OwnerID != "rina" {
		t.Fatal("expected Rina refused someone else's computer")
	}
}

func TestABotCannotMoveToAnotherMembersComputer(t *testing.T) {
	script, _ := loggingRuntime(t)
	test := newFixture(t, script)
	test.sizeLocal(t, 32, 65536)
	test.addMember(t, "irfan", store.RoleOwner)
	test.addBot(t, "scout")
	created, _ := test.service.CreateComputer(context.Background(), NewComputer{OwnerID: "irfan", Name: "irfans", MachineID: store.LocalMachineID, CPUs: 1, MemoryMB: 1024}, func(string) {})

	if err := test.service.Move(context.Background(), "scout", created.ID, false); err == nil {
		t.Fatal("expected the move refused")
	}
}

func TestTheOwnerCanDeleteAMembersComputerAndItsBotsLoseIt(t *testing.T) {
	saving := newSavingFixture(t)
	test := saving.fixture
	owner := member.WithCurrent(context.Background(), store.Member{ID: "irfan", Role: store.RoleOwner})
	rina := test.addMember(t, "rina", store.RoleMember)
	saving.addBotOn(t, "scout", "rina", "")
	created, _ := test.service.CreateComputer(context.Background(), NewComputer{OwnerID: "rina", Name: "rinas", MachineID: store.LocalMachineID, CPUs: 1, MemoryMB: 1024}, func(string) {})
	test.store.SetBotComputer(context.Background(), "scout", created.ID)

	if err := test.service.DeleteComputer(rina, created.ID); err == nil {
		t.Fatal("expected Rina to move her bot first")
	}
	if err := test.service.DeleteComputer(owner, created.ID); err != nil {
		t.Fatalf("expected the owner to delete it: %v", err)
	}

	computerID, _ := test.store.BotComputer(context.Background(), "scout")
	if computerID != "" {
		t.Fatalf("expected the bot to have no computer, got %q", computerID)
	}
}

func TestTheOwnerSeesArchivedComputersOfRemovedMembers(t *testing.T) {
	script, _ := loggingRuntime(t)
	test := newFixture(t, script)
	test.sizeLocal(t, 32, 65536)
	owner := test.addMember(t, "irfan", store.RoleOwner)
	test.addMember(t, "rina", store.RoleMember)
	test.service.CreateComputer(context.Background(), NewComputer{OwnerID: "rina", Name: "rinas", MachineID: store.LocalMachineID, CPUs: 1, MemoryMB: 1024}, func(string) {})

	if err := test.service.ArchiveAllOf(context.Background(), "rina"); err != nil {
		t.Fatalf("archive: %v", err)
	}

	listed, _ := test.service.Computers(owner)
	found := false
	for _, computer := range listed {
		if computer.Name == "rinas" && computer.Status == api.ComputerArchived {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected the archived computer listed for the owner, got %+v", listed)
	}
}
