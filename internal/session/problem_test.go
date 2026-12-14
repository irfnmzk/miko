package session

import (
	"strings"
	"testing"

	"github.com/irfnmzk/miko/internal/problem"
)

func expectProblem(t *testing.T, err error, fragment string) {
	t.Helper()
	message, isProblem := problem.Message(err)
	if !isProblem || !strings.Contains(message, fragment) {
		t.Fatalf("expected a problem mentioning %q, got %v", fragment, err)
	}
}
