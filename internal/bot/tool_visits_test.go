package bot

import (
	"strings"
	"testing"
)

func TestEachRequestWithAToolTokenCountsAsAVisitToItsServer(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	server := test.bots.toolServer(created.ID)
	token := strings.TrimPrefix(server.Headers[0].Value, "Bearer ")

	test.bots.ResolveTools(token)
	test.bots.ResolveTools(token)

	if visits := test.bots.ToolServerVisits(server); visits != 2 {
		t.Fatalf("expected 2 visits, got %d", visits)
	}
}

func TestARefusedTokenCountsNoVisit(t *testing.T) {
	test := newFixture(t)
	created := createBot(t, test)
	server := test.bots.toolServer(created.ID)

	test.bots.ResolveTools("forged")

	if visits := test.bots.ToolServerVisits(server); visits != 0 {
		t.Fatalf("expected no visits, got %d", visits)
	}
}
