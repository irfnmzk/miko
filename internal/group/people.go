package group

import (
	"context"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/store"
)

var (
	errNotInGroup      = problem.New("You are not in this group.")
	errNotYourBot      = problem.New("Only a bot's owner can add it to a group.")
	errNotGroupOwner   = problem.New("Only the person who made the group can do this.")
	errRemoveOthersBot = problem.New("Only the bot's owner or the person who made the group can take a bot out.")
	errPersonMissing   = problem.New("One of the chosen people is no longer in this workspace.")
)

func (service *Service) groupOfViewer(ctx context.Context, id string) (store.Group, error) {
	record, err := service.options.Store.GroupFor(ctx, id, member.CurrentID(ctx))
	if err != nil {
		if _, exists := service.options.Store.Group(ctx, id); exists == nil {
			return store.Group{}, errNotInGroup
		}
		return store.Group{}, err
	}
	return record, nil
}

func (service *Service) checkPeople(ctx context.Context, ownerID string, ids []string) ([]string, error) {
	people := []string{ownerID}
	for _, id := range ids {
		if id == ownerID || contains(people, id) {
			continue
		}
		record, err := service.options.Store.Member(ctx, id)
		if err != nil || record.Removed() {
			return nil, errPersonMissing
		}
		people = append(people, id)
	}
	return people, nil
}

func (service *Service) checkBotChanges(ctx context.Context, record store.Group, wanted []string) error {
	viewerID := member.CurrentID(ctx)
	for _, id := range wanted {
		if contains(record.BotIDs, id) {
			continue
		}
		bot, err := service.options.Store.Bot(ctx, id)
		if err != nil {
			return err
		}
		if bot.OwnerID != viewerID {
			return errNotYourBot
		}
	}
	for _, id := range record.BotIDs {
		if contains(wanted, id) {
			continue
		}
		bot, err := service.options.Store.Bot(ctx, id)
		if err != nil {
			continue
		}
		if bot.OwnerID != viewerID && record.OwnerID != viewerID {
			return errRemoveOthersBot
		}
	}
	return nil
}

func (service *Service) changePeople(ctx context.Context, record store.Group, wanted []string) error {
	viewerID := member.CurrentID(ctx)
	people, err := service.checkPeople(ctx, record.OwnerID, wanted)
	if err != nil {
		return err
	}
	leavingOnlyMyself := len(people) == len(record.PeopleIDs)-1 && !contains(people, viewerID)
	if record.OwnerID != viewerID && !leavingOnlyMyself {
		return errNotGroupOwner
	}
	if err := service.options.Store.SetGroupPeople(ctx, record.ID, people); err != nil {
		return err
	}
	return service.dropBotsOfGonePeople(ctx, record, people)
}

func (service *Service) dropBotsOfGonePeople(ctx context.Context, record store.Group, people []string) error {
	kept := []string{}
	for _, id := range record.BotIDs {
		bot, err := service.options.Store.Bot(ctx, id)
		if err == nil && contains(people, bot.OwnerID) {
			kept = append(kept, id)
		}
	}
	if len(kept) == len(record.BotIDs) {
		return nil
	}
	return service.options.Store.SetGroupMembers(ctx, record.ID, kept)
}

func (service *Service) LeaveAll(ctx context.Context, memberID string) error {
	groups, err := service.options.Store.GroupsOf(ctx, memberID)
	if err != nil {
		return err
	}
	for _, record := range groups {
		people := []string{}
		for _, id := range record.PeopleIDs {
			if id != memberID {
				people = append(people, id)
			}
		}
		if err := service.dropBotsOfGonePeople(ctx, record, people); err != nil {
			return err
		}
		if err := service.handOver(ctx, record, memberID, people); err != nil {
			return err
		}
		service.options.Publisher.PublishTo(memberID, api.Event{Type: api.EventGroupRemoved, GroupID: record.ID})
	}
	return nil
}

func (service *Service) handOver(ctx context.Context, record store.Group, leavingID string, remaining []string) error {
	if record.OwnerID != leavingID || len(remaining) == 0 {
		return nil
	}
	return service.options.Store.SetGroupOwner(ctx, record.ID, remaining[0])
}

func (service *Service) publishRemovedTo(memberIDs []string, groupID string) {
	for _, memberID := range memberIDs {
		service.options.Publisher.PublishTo(memberID, api.Event{Type: api.EventGroupRemoved, GroupID: groupID})
	}
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
