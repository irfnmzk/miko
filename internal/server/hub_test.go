package server

import (
	"encoding/json"
	"testing"

	"github.com/irfnmzk/miko/internal/api"
)

type fixedAudience struct{ memberIDs []string }

func (audience fixedAudience) Of(api.Event) (bool, []string) { return false, audience.memberIDs }

func (audience fixedAudience) Saw(api.Event) {}

func TestAMemberIsWatchingOnlyWhileOneOfTheirWindowsHasFocus(t *testing.T) {
	hub := NewHub()
	phone := hub.subscribe("irfan")
	laptop := hub.subscribe("irfan")

	hub.setFocused(laptop, true)
	if !hub.Watching("irfan") {
		t.Fatal("a focused laptop does not count as watching")
	}
	hub.setFocused(laptop, false)
	hub.setFocused(phone, false)
	if hub.Watching("irfan") {
		t.Fatal("windows without focus count as watching")
	}
	hub.setFocused(phone, true)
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

func TestANoticeReachesOnlyThatMembersWindows(t *testing.T) {
	hub := NewHub()
	irfan := hub.subscribe("irfan")
	rina := hub.subscribe("rina")

	hub.DeliverNotice("irfan", api.PushNotice{Title: "Scout", Body: "Done", URL: "/bots/scout", Tag: "scout-chat"})

	var event api.Event
	if err := json.Unmarshal(<-irfan, &event); err != nil {
		t.Fatalf("read event: %v", err)
	}
	if event.Type != api.EventNotice || event.Notice == nil || event.Notice.URL != "/bots/scout" {
		t.Fatalf("event = %+v", event)
	}
	if len(rina) != 0 {
		t.Fatal("the notice reached another member")
	}
}
