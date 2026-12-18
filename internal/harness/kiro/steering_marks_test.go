package kiro

import "testing"

func TestASteeringAcknowledgementNeverReachesTheChat(t *testing.T) {
	marks := newSteeringMarks()
	text := marks.clean("s1", "Siap, aku stop.\n\n[STEERING steer-4ce032af-cec7: Menghentikan pekerjaan.]") + marks.release("s1")
	if text != "Siap, aku stop.\n\n" {
		t.Fatalf("text = %q", text)
	}
}

func TestASteeringAcknowledgementSplitAcrossChunksIsHeldBackAndRemoved(t *testing.T) {
	marks := newSteeringMarks()
	var shown string
	for _, chunk := range []string{"Done. [STEER", "ING steer-abc: stop", "ping now] Next ", "step."} {
		shown += marks.clean("s1", chunk)
	}
	shown += marks.release("s1")
	if shown != "Done. Next step." {
		t.Fatalf("shown = %q", shown)
	}
}

func TestOtherBracketsPassThroughAtOnce(t *testing.T) {
	marks := newSteeringMarks()
	if shown := marks.clean("s1", "See [the docs](https://example.com) and [x"); shown != "See [the docs](https://example.com) and [x" {
		t.Fatalf("shown = %q", shown)
	}
}

func TestHeldTextComesBackWhenTheTurnEnds(t *testing.T) {
	marks := newSteeringMarks()
	shown := marks.clean("s1", "Almost [STEER")
	if shown != "Almost " || marks.release("s1") != "[STEER" {
		t.Fatalf("shown = %q", shown)
	}
}
