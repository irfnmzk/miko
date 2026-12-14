package desktop

import "testing"

func TestTheQuitQuestionCountsTheWorkingAgents(t *testing.T) {
	cases := map[int]string{
		1: "1 agent is still working. Quitting stops it.",
		3: "3 agents are still working. Quitting stops them.",
	}
	for working, expected := range cases {
		if got := quitQuestion(working); got != expected {
			t.Fatalf("for %d agents expected %q, got %q", working, expected, got)
		}
	}
}
