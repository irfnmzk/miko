package watcher

import (
	"strings"
	"testing"
)

const notifications = `{"data": {"items": [
  {"id": 1, "title": "Review #12", "state": "open"},
  {"id": 2, "title": "Review #13", "state": "open"}
]}}`

func TestItemsAreFoundByPathAndNamedByTheirKey(t *testing.T) {
	filter := Filter{Items: "data.items", Key: "id", Watch: []string{"state"}}

	items, err := filter.Extract(notifications)

	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if len(items) != 2 || items[0].Key != "1" || items[1].Watched[0] != "open" {
		t.Fatalf("unexpected items %+v", items)
	}
	if !strings.Contains(items[0].Body, `"title":"Review #12"`) {
		t.Fatalf("the body keeps the whole item, got %q", items[0].Body)
	}
}

func TestADotMeansTheResultIsTheList(t *testing.T) {
	items, err := Filter{Items: ".", Key: "id"}.Extract(`[{"id": "a"}, {"id": "b"}]`)

	if err != nil || len(items) != 2 {
		t.Fatalf("expected 2 items, got %v %v", items, err)
	}
}

func TestAWrongPathNamesTheKeysThatExist(t *testing.T) {
	_, err := Filter{Items: "data.issues", Key: "id"}.Extract(notifications)

	if err == nil || !strings.Contains(err.Error(), "items") {
		t.Fatalf("expected the error to list the real keys, got %v", err)
	}
}

func TestAPathToSomethingOtherThanAListIsRefused(t *testing.T) {
	_, err := Filter{Items: "data", Key: "id"}.Extract(notifications)

	if err == nil || !strings.Contains(err.Error(), "not a list") {
		t.Fatalf("got %v", err)
	}
}

func TestAKeyThatNoItemHasIsRefused(t *testing.T) {
	_, err := Filter{Items: "data.items", Key: "number"}.Extract(notifications)

	if err == nil || !strings.Contains(err.Error(), "no item has key") {
		t.Fatalf("got %v", err)
	}
}

func TestTextThatIsNotJSONIsRefusedWhenItemsAreAsked(t *testing.T) {
	_, err := Filter{Items: "data", Key: "id"}.Extract("# Inbox\n- one")

	if err == nil || !strings.Contains(err.Error(), "not JSON") {
		t.Fatalf("got %v", err)
	}
}

func TestWithoutItemsTheWholeResultIsOneItem(t *testing.T) {
	items, err := Filter{}.Extract("# Inbox\n- one")

	if err != nil || len(items) != 1 || items[0].Body != "# Inbox\n- one" {
		t.Fatalf("got %+v %v", items, err)
	}
}

func TestLargeNumberKeysKeepAllTheirDigits(t *testing.T) {
	items, _ := Filter{Items: ".", Key: "id"}.Extract(`[{"id": 1234567890123456789}]`)

	if items[0].Key != "1234567890123456789" {
		t.Fatalf("got %q", items[0].Key)
	}
}

func TestOnlyKeysNotSeenBeforeAreNew(t *testing.T) {
	filter := Filter{Items: "data.items", Key: "id"}
	items, _ := filter.Extract(notifications)
	seen := []SeenItem{{Key: "1"}}

	events := Compare(seen, items, nil)

	if len(events.New) != 1 || events.New[0].Key != "2" || len(events.Changed) != 0 {
		t.Fatalf("expected only item 2 as new, got %+v", events)
	}
}

func TestAChangeInAWatchedFieldIsAnEvent(t *testing.T) {
	filter := Filter{Items: "data.items", Key: "id", Watch: []string{"state"}}
	items, _ := filter.Extract(notifications)
	seen := []SeenItem{{Key: "1", Watched: []string{"draft"}}, {Key: "2", Watched: []string{"open"}}}

	events := Compare(seen, items, filter.Watch)

	if len(events.New) != 0 || len(events.Changed) != 1 {
		t.Fatalf("expected one changed item, got %+v", events)
	}
	field := events.Changed[0].Fields[0]
	if field.Field != "state" || field.Before != "draft" || field.After != "open" {
		t.Fatalf("unexpected change %+v", field)
	}
}

func TestAnItemThatLeftAndCameBackIsNotNewAgain(t *testing.T) {
	filter := Filter{Items: ".", Key: "id"}
	first, _ := filter.Extract(`[{"id": 1}, {"id": 2}]`)
	second, _ := filter.Extract(`[{"id": 2}]`)
	third, _ := filter.Extract(`[{"id": 1}, {"id": 2}]`)
	seen := Remember(nil, first)
	seen = Remember(seen, second)

	events := Compare(seen, third, nil)

	if events.Count() != 0 {
		t.Fatalf("item 1 was seen before, got %+v", events)
	}
}

func TestRememberedItemsAreCapped(t *testing.T) {
	items := []Item{}
	for index := 0; index < maxSeenItems+50; index++ {
		items = append(items, Item{Key: strings.Repeat("k", 1+index%7) + string(rune('a'+index%26)) + string(rune(index))})
	}

	remembered := Remember(nil, items)

	if len(remembered) != maxSeenItems {
		t.Fatalf("expected %d, got %d", maxSeenItems, len(remembered))
	}
}
