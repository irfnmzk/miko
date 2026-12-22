package connection

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/member"
	"github.com/irfnmzk/miko/internal/problem"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

const (
	proposalPending = "pending"
	maxReasonLength = 200
)

var ErrProposalSettled = problem.New("This card is already answered.")

type ProposalRequest struct {
	BotID         string
	BotSessionID  string
	ChatSessionID string
	URL           string
	Service       string
	Reason        string
	FoundAt       string
}

func (service *Service) Propose(ctx context.Context, request ProposalRequest) (string, error) {
	serverURL, err := checkServerURL(request.URL, service.options.AllowLocal)
	if err != nil {
		return "", err
	}
	reason := strings.TrimSpace(request.Reason)
	if len([]rune(reason)) > maxReasonLength {
		return "", errors.New("keep the reason to one short line")
	}
	request.URL, request.Reason = serverURL.String(), reason
	if _, err := service.options.Store.OpenConnectionProposal(ctx, request.BotID, request.URL); err == nil {
		return "The user already has a card for this server. End your turn and wait for their answer.", nil
	}
	ownerID, err := service.ownerOfBot(ctx, request.BotID)
	if err != nil {
		return "", err
	}
	existing, err := service.options.Store.ConnectionByURL(ctx, ownerID, request.URL)
	if err == nil {
		return service.proposeAccess(ctx, request, existing)
	}
	if !errors.Is(err, store.ErrNotFound) {
		return "", err
	}
	check, err := service.checkNamed(ctx, request.URL, request.Service)
	if err != nil {
		return "", err
	}
	proposal := service.newProposal(request, api.ConnectionCardConnect, check.Title, check.Icon, check.AuthKind)
	return service.postProposal(ctx, request, proposal, "Can I connect "+check.Title+"?")
}

func (service *Service) proposeAccess(ctx context.Context, request ProposalRequest, existing store.Connection) (string, error) {
	granted, err := service.options.Store.HasConnection(ctx, request.BotID, existing.ID)
	if err != nil {
		return "", err
	}
	if granted {
		return fmt.Sprintf("You already have %s. Use find_tools to find its tools.", existing.Title), nil
	}
	proposal := service.newProposal(request, api.ConnectionCardAccess, existing.Title, existing.Icon, api.ConnectionAuthKind(existing.AuthKind))
	proposal.ConnectionID = existing.ID
	return service.postProposal(ctx, request, proposal, "Can I use "+existing.Title+"?")
}

func (service *Service) newProposal(request ProposalRequest, kind api.ConnectionCardKind, title string, icon string, authKind api.ConnectionAuthKind) store.ConnectionProposal {
	now := service.options.Now()
	return store.ConnectionProposal{
		ID: newID(), BotID: request.BotID, Kind: string(kind), URL: request.URL, Title: title, Icon: icon,
		AuthKind: string(authKind), Reason: request.Reason, FoundAt: strings.TrimSpace(request.FoundAt),
		State: proposalPending, CreatedAt: now, UpdatedAt: now,
	}
}

func (service *Service) postProposal(ctx context.Context, request ProposalRequest, proposal store.ConnectionProposal, text string) (string, error) {
	card := api.ConnectionCard{
		ProposalID: proposal.ID, Kind: api.ConnectionCardKind(proposal.Kind), BotID: proposal.BotID,
		Title: proposal.Title, Icon: proposal.Icon, Domain: domainOf(proposal.URL),
		AuthKind: api.ConnectionAuthKind(proposal.AuthKind), Reason: proposal.Reason, FoundAt: proposal.FoundAt,
		ConnectionID: proposal.ConnectionID,
	}
	item, err := service.options.Sessions.AddConnectionCard(ctx, session.ConnectionCardRequest{
		ChatSessionID: request.ChatSessionID, BotSessionID: request.BotSessionID, Text: text, Card: card,
	})
	if err != nil {
		return "", err
	}
	proposal.ItemID = item.ID
	if err := service.options.Store.CreateConnectionProposal(ctx, proposal); err != nil {
		return "", err
	}
	service.botChanged(ctx, request.BotID, request.ChatSessionID)
	return "The user sees a card for " + proposal.Title + ". End your turn now and write nothing more; you get a new message when they answer. Never ask for keys or passwords in the chat.", nil
}

func (service *Service) requireCardActor(ctx context.Context, itemID string) (store.Item, error) {
	item, err := service.options.Store.Item(ctx, itemID)
	if err != nil {
		return store.Item{}, err
	}
	if err := service.options.Sessions.RequireCardActor(ctx, item); err != nil {
		return store.Item{}, err
	}
	return item, nil
}

func (service *Service) pendingProposal(ctx context.Context, id string, kind api.ConnectionCardKind) (store.ConnectionProposal, error) {
	proposal, err := service.options.Store.ConnectionProposal(ctx, id)
	if err != nil {
		return store.ConnectionProposal{}, err
	}
	if _, err := service.requireCardActor(ctx, proposal.ItemID); err != nil {
		return store.ConnectionProposal{}, err
	}
	if proposal.Kind != string(kind) {
		return store.ConnectionProposal{}, store.ErrNotFound
	}
	if proposal.State != proposalPending {
		return store.ConnectionProposal{}, ErrProposalSettled
	}
	return proposal, nil
}

func (service *Service) ConnectProposal(ctx context.Context, id string, request api.ConnectRequest) (api.ConnectResponse, error) {
	proposal, err := service.pendingProposal(ctx, id, api.ConnectionCardConnect)
	if err != nil {
		return api.ConnectResponse{}, err
	}
	onConnected := func(ctx context.Context, connection store.Connection) {
		service.options.Store.GrantConnection(ctx, proposal.BotID, connection.ID)
		service.publishConnections()
		note := fmt.Sprintf("The user connected %s. Its tools are yours now: find them with find_tools, then call them with use_tool.", connection.Title)
		service.settle(ctx, proposal, api.ConnectionCardConnected, connection.ID, note)
	}
	ownerID := member.CurrentID(ctx)
	if existing, err := service.options.Store.ConnectionByURL(ctx, ownerID, proposal.URL); err == nil {
		onConnected(ctx, existing)
		summary := service.summary(ctx, existing)
		return api.ConnectResponse{Connection: &summary}, nil
	}
	draft := connectionDraft{ownerID: ownerID, url: proposal.URL, title: proposal.Title, icon: proposal.Icon}
	return service.connect(ctx, draft, api.ConnectionAuthKind(proposal.AuthKind), request.Origin, onConnected)
}

func (service *Service) AllowProposal(ctx context.Context, id string) error {
	proposal, err := service.pendingProposal(ctx, id, api.ConnectionCardAccess)
	if err != nil {
		return err
	}
	if err := service.options.Store.GrantConnection(ctx, proposal.BotID, proposal.ConnectionID); err != nil {
		return err
	}
	service.publishConnections()
	note := fmt.Sprintf("The user let you use %s. Find its tools with find_tools, then call them with use_tool.", proposal.Title)
	return service.settle(ctx, proposal, api.ConnectionCardAllowed, proposal.ConnectionID, note)
}

func (service *Service) DismissCard(ctx context.Context, itemID string) error {
	proposal, err := service.options.Store.ConnectionProposalOfItem(ctx, itemID)
	if err != nil {
		return err
	}
	return service.DismissProposal(ctx, proposal.ID)
}

func (service *Service) DismissProposal(ctx context.Context, id string) error {
	proposal, err := service.options.Store.ConnectionProposal(ctx, id)
	if err != nil {
		return err
	}
	if _, err := service.requireCardActor(ctx, proposal.ItemID); err != nil {
		return err
	}
	if proposal.State != proposalPending {
		return ErrProposalSettled
	}
	if proposal.Kind == string(api.ConnectionCardAccess) {
		note := fmt.Sprintf("The user did not give you access to %s. Continue without it, or tell them what you need it for.", proposal.Title)
		return service.settle(ctx, proposal, api.ConnectionCardDenied, "", note)
	}
	note := fmt.Sprintf("The user dismissed connecting %s. Do not propose it again unless they ask.", proposal.Title)
	return service.settle(ctx, proposal, api.ConnectionCardDismissed, "", note)
}

func (service *Service) settle(ctx context.Context, proposal store.ConnectionProposal, state api.ConnectionCardState, connectionID string, note string) error {
	proposal.State = string(state)
	if connectionID != "" {
		proposal.ConnectionID = connectionID
	}
	proposal.UpdatedAt = service.options.Now()
	if err := service.options.Store.UpdateConnectionProposal(ctx, proposal); err != nil {
		return err
	}
	card, err := service.options.Sessions.SettleConnectionCard(ctx, proposal.ItemID, state, connectionID, note)
	if err != nil && !errors.Is(err, session.ErrCardAnswered) {
		return err
	}
	service.botChanged(ctx, proposal.BotID, card.SessionID)
	return nil
}
