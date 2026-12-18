package fleet

import (
	"context"
	"fmt"

	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

var (
	errNotYourComputer = problem.New("That computer belongs to someone else.")
	errNotYourBot      = problem.New("Only the bot's owner can do this.")
)

type quotaChange struct {
	ownerID        string
	exceptID       string
	cpus           float64
	memoryMB       int
	addsComputer   bool
	standaloneOnly bool
}

func (service *Service) checkQuota(ctx context.Context, change quotaChange) error {
	if change.ownerID == "" || change.standaloneOnly {
		return nil
	}
	owner, err := service.options.Store.Member(ctx, change.ownerID)
	if err != nil || owner.IsOwner() {
		return nil
	}
	usage, err := service.usageWithout(ctx, change.ownerID, change.exceptID)
	if err != nil {
		return err
	}
	if change.addsComputer && usage.Computers+1 > owner.ComputerLimit {
		return problem.New(fmt.Sprintf("Your limit is %s. Ask the workspace owner for more.", computersText(owner.ComputerLimit)))
	}
	if usage.CPUs+change.cpus > owner.CPULimit {
		return problem.New(fmt.Sprintf("That needs more than your limit of %g CPUs in all. Ask the workspace owner for more.", owner.CPULimit))
	}
	if usage.MemoryMB+change.memoryMB > owner.MemoryLimitMB {
		return problem.New(fmt.Sprintf("That needs more than your limit of %s memory in all. Ask the workspace owner for more.", memoryText(owner.MemoryLimitMB)))
	}
	return nil
}

func (service *Service) usageWithout(ctx context.Context, ownerID string, exceptID string) (store.MemberUsage, error) {
	usage, err := service.options.Store.MemberUsage(ctx, ownerID, service.options.Now())
	if err != nil || exceptID == "" {
		return usage, err
	}
	excepted, err := service.options.Store.Computer(ctx, exceptID)
	if err != nil || excepted.Standalone() || excepted.Released() || excepted.Archived() {
		return usage, nil
	}
	usage.Computers--
	usage.CPUs -= excepted.CPUs
	usage.MemoryMB -= excepted.MemoryMB
	return usage, nil
}

func computersText(count int) string {
	if count == 1 {
		return "1 computer"
	}
	return fmt.Sprintf("%d computers", count)
}

func memoryText(memoryMB int) string {
	return fmt.Sprintf("%g GB", float64(memoryMB)/1024)
}

func (service *Service) ownComputer(ctx context.Context, computerID string) (store.Computer, error) {
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return store.Computer{}, err
	}
	current, found := member.Current(ctx)
	if !found || current.IsOwner() || current.ID == record.OwnerID {
		return record, nil
	}
	return store.Computer{}, errNotYourComputer
}

func (service *Service) botOwner(ctx context.Context, botID string) (string, error) {
	bot, err := service.options.Store.Bot(ctx, botID)
	if err != nil {
		return "", err
	}
	return bot.OwnerID, nil
}

func (service *Service) requireBotOwner(ctx context.Context, botID string) error {
	ownerID, err := service.botOwner(ctx, botID)
	if err != nil {
		return err
	}
	if current, found := member.Current(ctx); found && current.ID != ownerID {
		return errNotYourBot
	}
	return nil
}

func (service *Service) computerForBot(ctx context.Context, botID string, computerID string) (store.Computer, error) {
	ownerID, err := service.botOwner(ctx, botID)
	if err != nil {
		return store.Computer{}, err
	}
	record, err := service.options.Store.Computer(ctx, computerID)
	if err != nil {
		return store.Computer{}, err
	}
	if service.ownerOf(ctx, record) != ownerID || record.Archived() {
		return store.Computer{}, errNotYourComputer
	}
	return record, nil
}

func (service *Service) visibleTo(ctx context.Context, record store.Computer) bool {
	current, found := member.Current(ctx)
	if found && current.IsOwner() {
		return true
	}
	if record.Archived() {
		return false
	}
	return !found || current.ID == record.OwnerID
}

func (service *Service) clearForDelete(ctx context.Context, record store.Computer, botIDs []string) error {
	if len(botIDs) == 0 {
		return nil
	}
	if member.RequireOwner(ctx) != nil || record.OwnerID == member.CurrentID(ctx) {
		return problem.New("Move this computer's bots to another computer first.")
	}
	for _, botID := range botIDs {
		if service.botBusy(ctx, botID) {
			return problem.New("A bot on this computer is working. Delete it when the bot is done.")
		}
	}
	for _, botID := range botIDs {
		if err := service.SaveBot(ctx, botID); err != nil {
			return problem.New(fmt.Sprintf("Couldn't save a bot's files before deleting its computer: %s", describe(err)))
		}
		service.forgetRestored(botID)
	}
	for _, botID := range botIDs {
		if err := service.options.Store.SetBotComputer(ctx, botID, ""); err != nil {
			return err
		}
		service.botChanged(ctx, botID)
	}
	return nil
}

func (service *Service) ArchiveAllOf(ctx context.Context, ownerID string) error {
	records, err := service.options.Store.Computers(ctx)
	if err != nil {
		return err
	}
	for _, record := range records {
		if record.OwnerID != ownerID || record.Archived() {
			continue
		}
		if err := service.archive(ctx, record); err != nil {
			return err
		}
	}
	service.publishChanged()
	return nil
}

func (service *Service) archive(ctx context.Context, record store.Computer) error {
	if !record.Standalone() && !record.PC() && !record.Released() {
		if err := service.removeContainer(ctx, record.ID); err != nil {
			return err
		}
		service.forget(record.ID)
	}
	service.dropTunnel(record.ID)
	now := service.options.Now()
	record.ArchivedAt, record.UpdatedAt = now, now
	if record.ReleasedAt.IsZero() && !record.Standalone() && !record.PC() {
		record.ReleasedAt = now
	}
	record.TokenHash, record.JoinHash = "", ""
	return service.options.Store.UpdateComputer(ctx, record)
}
