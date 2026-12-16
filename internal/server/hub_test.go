package server

import (
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

type fixedAudience struct{ memberIDs []string }

func (audience fixedAudience) Of(api.Event) (bool, []string) { return false, audience.memberIDs }

func (audience fixedAudience) Saw(api.Event) {}

func TestAMemberIsWatchingOnlyWhileOneOfTheirWindowsIsVisible(t *testing.T) {
	hub := NewHub()
	phone := hub.subscribe("irfan")
	laptop := hub.subscribe("irfan")

	hub.setVisible(laptop, true)
	if !hub.Watching("irfan") {
		t.Fatal("a visible laptop does not count as watching")
	}
	hub.setVisible(laptop, false)
	hub.setVisible(phone, false)
	if hub.Watching("irfan") {
		t.Fatal("hidden windows count as watching")
	}
	hub.setVisible(phone, true)
	hub.unsubscribe(phone)
	if hub.Watching("irfan") {
		t.Fatal("a closed window still counts as watching")
	}
	if hub.Watching("rina") {
		t.Fatal("someone without windows counts as watching")
	}
}

func TestPublishTellsListenersWhoTheEventIsFor(t *testing.T) {
	hub := NewHub()
	hub.SetAudience(fixedAudience{memberIDs: []string{"irfan", "rina"}})
	var told []string
	hub.OnPublish(func(event api.Event, memberIDs []string) { told = memberIDs })

	hub.Publish(api.Event{Type: api.EventItemAdded, SessionID: "launch-chat"})

	if len(told) != 2 || told[0] != "irfan" || told[1] != "rina" {
		t.Fatalf("listener told %v", told)
	}
}
