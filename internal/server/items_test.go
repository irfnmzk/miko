package server

import "testing"

func TestItemPageLimitDefaultsAndBounds(t *testing.T) {
	tests := []struct {
		name  string
		input string
		limit int
		valid bool
	}{
		{name: "default", input: "", limit: itemPageSize, valid: true},
		{name: "minimum", input: "1", limit: 1, valid: true},
		{name: "maximum", input: "500", limit: maximumItemPageSize, valid: true},
		{name: "zero", input: "0", valid: false},
		{name: "too large", input: "501", valid: false},
		{name: "word", input: "many", valid: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			limit, valid := itemPageLimit(test.input)
			if limit != test.limit || valid != test.valid {
				t.Fatalf("itemPageLimit(%q) = (%d, %t), want (%d, %t)", test.input, limit, valid, test.limit, test.valid)
			}
		})
	}
}
