package instance

import (
	"errors"
	"testing"
)

func TestASecondLockOnTheSameHomeIsRefused(t *testing.T) {
	directory := t.TempDir()
	first, err := Claim(directory)
	if err != nil {
		t.Fatalf("first lock: %v", err)
	}

	_, err = Claim(directory)

	if !errors.Is(err, ErrInUse) {
		t.Fatalf("expected ErrInUse, got %v", err)
	}
	first.Release()
	again, err := Claim(directory)
	if err != nil {
		t.Fatalf("expected the lock to be free after release, got %v", err)
	}
	again.Release()
}
