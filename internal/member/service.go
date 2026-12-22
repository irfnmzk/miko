package member

import (
	"context"
	"strings"
	"time"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	maxNameLength        = 40
	workspaceNameSetting = "name"
)

var (
	ErrOwnerOnly      = problem.New("Only the workspace owner can do this.")
	errNameMissing    = problem.New("Enter a name.")
	errNameTaken      = problem.New("Someone in this workspace already uses that name.")
	errRemoveOwner    = problem.New("The workspace owner cannot be removed.")
	errNegativeLimit  = problem.New("Limits cannot be below zero.")
	errOverBotLimit   = problem.New("You have reached your bot limit. Ask the workspace owner for more.")
	errOverSpendLimit = problem.New("this month's spending limit is used up. The workspace owner can raise it.")
)

type Remover func(ctx context.Context, memberID string) error

type Publisher interface {
	Publish(event api.Event)
}

type Options struct {
	Store     *store.Store
	OnRemove  Remover
	Publisher Publisher
	Now       func() time.Time
}

type Service struct {
	options Options
}

func NewService(options Options) *Service {
	if options.Now == nil {
		options.Now = time.Now
	}
	return &Service{options: options}
}

func (service *Service) SetRemover(remover Remover) {
	service.options.OnRemove = remover
}

func (service *Service) Me(ctx context.Context) (api.Me, error) {
	current, err := service.current(ctx)
	if err != nil {
		return api.Me{}, err
	}
	workspaceName, err := service.WorkspaceName(ctx)
	if err != nil {
		return api.Me{}, err
	}
	usage, err := service.usageOf(ctx, current.ID)
	if err != nil {
		return api.Me{}, err
	}
	limits, err := service.limitsOf(ctx, current)
	if err != nil {
		return api.Me{}, err
	}
	return api.Me{
		ID:            current.ID,
		Name:          current.Name,
		Role:          api.MemberRole(current.Role),
		WorkspaceName: workspaceName,
		Limits:        limits,
		Usage:         usage,
	}, nil
}

func (service *Service) Rename(ctx context.Context, name string) error {
	current, err := service.current(ctx)
	if err != nil {
		return err
	}
	cleaned, err := cleanName(name)
	if err != nil {
		return err
	}
	taken, err := service.options.Store.MemberNameTaken(ctx, cleaned, current.ID)
	if err != nil {
		return err
	}
	if taken {
		return errNameTaken
	}
	if err := service.options.Store.RenameMember(ctx, current.ID, cleaned, service.options.Now()); err != nil {
		return err
	}
	service.PublishChanged()
	return nil
}

func (service *Service) PublishChanged() {
	if service.options.Publisher != nil {
		service.options.Publisher.Publish(api.Event{Type: api.EventMembersChanged})
	}
}

func (service *Service) WorkspaceName(ctx context.Context) (string, error) {
	return service.options.Store.WorkspaceSetting(ctx, workspaceNameSetting)
}

func (service *Service) RenameWorkspace(ctx context.Context, name string) error {
	if err := RequireOwner(ctx); err != nil {
		return err
	}
	cleaned, err := cleanName(name)
	if err != nil {
		return err
	}
	return service.options.Store.SetWorkspaceSetting(ctx, workspaceNameSetting, cleaned)
}

func (service *Service) List(ctx context.Context) ([]api.Member, error) {
	current, err := service.current(ctx)
	if err != nil {
		return nil, err
	}
	records, err := service.options.Store.Members(ctx)
	if err != nil {
		return nil, err
	}
	members := make([]api.Member, 0, len(records))
	for _, record := range records {
		listed := api.Member{
			ID:        record.ID,
			Name:      record.Name,
			Role:      api.MemberRole(record.Role),
			Me:        record.ID == current.ID,
			CreatedAt: record.CreatedAt.UTC().Format(time.RFC3339),
		}
		if current.IsOwner() {
			if err := service.addLimits(ctx, &listed, record); err != nil {
				return nil, err
			}
		}
		members = append(members, listed)
	}
	return members, nil
}

func (service *Service) addLimits(ctx context.Context, listed *api.Member, record store.Member) error {
	limits, err := service.limitsOf(ctx, record)
	if err != nil {
		return err
	}
	usage, err := service.usageOf(ctx, record.ID)
	if err != nil {
		return err
	}
	listed.Limits = &limits
	listed.Usage = &usage
	return nil
}

func (service *Service) SetLimits(ctx context.Context, memberID string, request api.UpdateMemberLimitsRequest) error {
	if err := RequireOwner(ctx); err != nil {
		return err
	}
	if hasNegativeAmount(request.Spend) || request.Bots < 0 || request.CPUs < 0 || request.MemoryMB < 0 || request.Computers < 0 || request.StorageMB < 0 {
		return errNegativeLimit
	}
	limits := store.MemberLimits{
		SpendLimits:    request.Spend,
		BotLimit:       request.Bots,
		CPULimit:       request.CPUs,
		MemoryLimitMB:  request.MemoryMB,
		ComputerLimit:  request.Computers,
		StorageLimitMB: request.StorageMB,
	}
	if err := service.options.Store.SetMemberLimits(ctx, memberID, limits, service.options.Now()); err != nil {
		return err
	}
	service.PublishChanged()
	return nil
}

func (service *Service) Remove(ctx context.Context, memberID string) error {
	if err := RequireOwner(ctx); err != nil {
		return err
	}
	record, err := service.options.Store.Member(ctx, memberID)
	if err != nil {
		return err
	}
	if record.IsOwner() {
		return errRemoveOwner
	}
	if service.options.OnRemove != nil {
		if err := service.options.OnRemove(ctx, memberID); err != nil {
			return err
		}
	}
	if err := service.options.Store.MarkMemberRemoved(ctx, memberID, service.options.Now()); err != nil {
		return err
	}
	service.PublishChanged()
	return nil
}

func (service *Service) Find(ctx context.Context, memberID string) (store.Member, error) {
	record, err := service.options.Store.Member(ctx, memberID)
	if err != nil {
		return store.Member{}, err
	}
	if record.Removed() {
		return store.Member{}, store.ErrNotFound
	}
	return record, nil
}

func (service *Service) CheckNewBot(ctx context.Context, memberID string) error {
	record, err := service.Find(ctx, memberID)
	if err != nil || record.IsOwner() {
		return err
	}
	usage, err := service.usageOf(ctx, memberID)
	if err != nil {
		return err
	}
	if usage.Bots >= record.BotLimit {
		return errOverBotLimit
	}
	return nil
}

func (service *Service) CheckSpend(ctx context.Context, memberID string, harnessID string) error {
	record, err := service.Find(ctx, memberID)
	if err != nil || record.IsOwner() {
		return err
	}
	limits, err := service.options.Store.MemberSpendLimits(ctx, memberID)
	if err != nil {
		return err
	}
	limit := limits[harnessID]
	if limit <= 0 {
		return nil
	}
	usage, err := service.options.Store.MemberUsage(ctx, memberID, service.monthStart())
	if err != nil {
		return err
	}
	if usage.Spent[harnessID] >= limit {
		return errOverSpendLimit
	}
	return nil
}

func hasNegativeAmount(amounts map[string]float64) bool {
	for _, amount := range amounts {
		if amount < 0 {
			return true
		}
	}
	return false
}

func (service *Service) current(ctx context.Context) (store.Member, error) {
	current, found := Current(ctx)
	if !found {
		return store.Member{}, store.ErrNotFound
	}
	return service.Find(ctx, current.ID)
}

func (service *Service) usageOf(ctx context.Context, memberID string) (api.MemberUsage, error) {
	usage, err := service.options.Store.MemberUsage(ctx, memberID, service.monthStart())
	if err != nil {
		return api.MemberUsage{}, err
	}
	return api.MemberUsage{
		Spent:        usage.Spent,
		Bots:         usage.Bots,
		CPUs:         usage.CPUs,
		MemoryMB:     usage.MemoryMB,
		Computers:    usage.Computers,
		StorageBytes: usage.StorageBytes,
	}, nil
}

func (service *Service) limitsOf(ctx context.Context, record store.Member) (api.MemberLimits, error) {
	spend, err := service.options.Store.MemberSpendLimits(ctx, record.ID)
	if err != nil {
		return api.MemberLimits{}, err
	}
	return api.MemberLimits{
		Spend:       spend,
		Bots:        record.BotLimit,
		CPUs:        record.CPULimit,
		MemoryMB:    record.MemoryLimitMB,
		Computers:   record.ComputerLimit,
		StorageMB:   record.StorageLimitMB,
		Unlimited:   record.IsOwner(),
		SpendResets: service.nextMonthStart().UTC().Format(time.RFC3339),
	}, nil
}

func (service *Service) monthStart() time.Time {
	now := service.options.Now()
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
}

func (service *Service) nextMonthStart() time.Time {
	return service.monthStart().AddDate(0, 1, 0)
}

func RequireOwner(ctx context.Context) error {
	current, found := Current(ctx)
	if !found || !current.IsOwner() {
		return ErrOwnerOnly
	}
	return nil
}

func cleanName(name string) (string, error) {
	cleaned := strings.Join(strings.Fields(name), " ")
	if cleaned == "" {
		return "", errNameMissing
	}
	if runes := []rune(cleaned); len(runes) > maxNameLength {
		cleaned = string(runes[:maxNameLength])
	}
	return cleaned, nil
}
