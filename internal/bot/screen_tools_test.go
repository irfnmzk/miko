package bot

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeScreen struct {
	mutex   sync.Mutex
	actions [][]string
	looks   int
}

func (screen *fakeScreen) look(ctx context.Context, botID string, token string) ([]byte, error) {
	screen.mutex.Lock()
	defer screen.mutex.Unlock()
	screen.looks++
	return []byte("jpeg"), nil
}

func (screen *fakeScreen) act(ctx context.Context, botID string, token string, action []string) error {
	screen.mutex.Lock()
	defer screen.mutex.Unlock()
	screen.actions = append(screen.actions, action)
	return nil
}

func withFakeScreen(test fixture) *fakeScreen {
	screen := &fakeScreen{}
	test.bots.options.Screen = ScreenControl{Look: screen.look, Act: screen.act}
	return screen
}

func TestComputerObserveReturnsAScreenshot(t *testing.T) {
	test := newFixture(t)
	withFakeScreen(test)
	created := createBot(t, test)

	result, err := callTool(t, test, created.ID, "computer_observe", map[string]any{})

	if err != nil || string(result.Image) != "jpeg" || result.ImageType != "image/jpeg" {
		t.Fatalf("unexpected observe result %+v, %v", result, err)
	}
}

func TestComputerActClicksAndReturnsTheNewScreen(t *testing.T) {
	test := newFixture(t)
	screen := withFakeScreen(test)
	created := createBot(t, test)

	result, err := callTool(t, test, created.ID, "computer_act", map[string]any{"action": "click", "x": 10, "y": 20})

	if err != nil || string(result.Image) != "jpeg" {
		t.Fatalf("unexpected act result %+v, %v", result, err)
	}
	if len(screen.actions) != 1 || !slices.Equal(screen.actions[0], []string{"click", "10", "20", "1", "1"}) {
		t.Fatalf("unexpected actions %v", screen.actions)
	}
}

func TestComputerActRefusesWhileTheUserHoldsTheScreen(t *testing.T) {
	test := newFixture(t)
	screen := withFakeScreen(test)
	created := createBot(t, test)
	test.bots.HoldScreen(context.Background(), created.ID, true)

	_, actErr := callTool(t, test, created.ID, "computer_act", map[string]any{"action": "key", "keys": "Return"})
	_, observeErr := callTool(t, test, created.ID, "computer_observe", map[string]any{})

	if actErr == nil || !strings.Contains(actErr.Error(), "the user has your screen") {
		t.Fatalf("expected the act to be refused, got %v", actErr)
	}
	if observeErr != nil || len(screen.actions) != 0 {
		t.Fatalf("looking must still work and nothing may be done, got %v and %v", observeErr, screen.actions)
	}
}

func TestTheUsersHoldOnTheScreenRunsOutWithoutARenewal(t *testing.T) {
	test := newFixture(t)
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	test.bots.options.Now = func() time.Time { return now }
	created := createBot(t, test)
	test.bots.HoldScreen(context.Background(), created.ID, true)

	now = now.Add(91 * time.Second)

	if test.bots.UserHoldsScreen(created.ID) {
		t.Fatal("the hold must run out after its lease")
	}
}

func TestGivingTheScreenBackEndsTheHold(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	test.bots.HoldScreen(context.Background(), created.ID, true)

	test.bots.HoldScreen(context.Background(), created.ID, false)

	if test.bots.UserHoldsScreen(created.ID) {
		t.Fatal("the hold must end when the user gives the screen back")
	}
}

func point(value int) *int {
	return &value
}

func TestScreenActionsBecomeScriptArguments(t *testing.T) {
	cases := []struct {
		action screenAction
		want   []string
	}{
		{screenAction{Action: "double_click", X: point(5), Y: point(6)}, []string{"click", "5", "6", "1", "2"}},
		{screenAction{Action: "right_click", X: point(5), Y: point(6)}, []string{"click", "5", "6", "3", "1"}},
		{screenAction{Action: "drag", X: point(1), Y: point(2), ToX: point(3), ToY: point(4)}, []string{"drag", "1", "2", "3", "4"}},
		{screenAction{Action: "type", Text: "hello"}, []string{"type", "hello"}},
		{screenAction{Action: "key", Keys: "ctrl+shift+t"}, []string{"key", "ctrl+shift+t"}},
		{screenAction{Action: "scroll", X: point(100), Y: point(100), Direction: "down"}, []string{"scroll", "100", "100", "5", "3"}},
		{screenAction{Action: "scroll", X: point(100), Y: point(100), Direction: "up", Amount: 500}, []string{"scroll", "100", "100", "4", "25"}},
	}
	for _, testCase := range cases {
		got, err := testCase.action.arguments()
		if err != nil || !slices.Equal(got, testCase.want) {
			t.Errorf("%+v: got %v, %v; want %v", testCase.action, got, err, testCase.want)
		}
	}
}

func TestBadScreenActionsAreRefused(t *testing.T) {
	cases := []screenAction{
		{Action: "click"},
		{Action: "click", X: point(1280), Y: point(10)},
		{Action: "click", X: point(-1), Y: point(10)},
		{Action: "key", Keys: "ctrl+l; rm -rf /"},
		{Action: "type"},
		{Action: "scroll", X: point(1), Y: point(1), Direction: "sideways"},
		{Action: "launch"},
	}
	for _, action := range cases {
		if _, err := action.arguments(); err == nil {
			t.Errorf("%+v must be refused", action)
		}
	}
}
