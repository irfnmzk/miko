package miko

import "testing"

func TestBrokenJSONWithRawNewlinesIsRepaired(t *testing.T) {
	raw, problem := normalizeArguments("{\"content\":\"a\nb\"}")

	if problem != "" || string(raw) != `{"content":"a\nb"}` {
		t.Fatalf("got %s / %s", raw, problem)
	}
}
