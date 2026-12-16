package computer

import (
	"errors"
	"fmt"

	"github.com/irfnmzk/miko/internal/problem"
)

var (
	ErrOffline    = errors.New("computer offline")
	ErrNoComputer = fmt.Errorf("%w: %w", ErrOffline, problem.New("you have no computer yet"))
)

func offlineProblem(message string) error {
	return fmt.Errorf("%w: %w", ErrOffline, problem.New(message))
}

func IsOffline(err error) bool {
	return errors.Is(err, ErrOffline)
}
