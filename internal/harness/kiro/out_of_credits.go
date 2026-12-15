package kiro

import (
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
)

var monthlyLimitSigns = []string{"monthly usage limit", "MONTHLY_REQUEST_COUNT"}

func promptError(err error) error {
	if isMonthlyLimit(err) {
		return fmt.Errorf("kiro prompt: %w: %v", harness.ErrOutOfCredits, err)
	}
	return fmt.Errorf("kiro prompt: %w", err)
}

func isMonthlyLimit(err error) bool {
	message := err.Error()
	for _, sign := range monthlyLimitSigns {
		if strings.Contains(message, sign) {
			return true
		}
	}
	return false
}
