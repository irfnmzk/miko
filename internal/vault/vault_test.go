package vault

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/irfnmzk/miko/internal/agent/login"
	"github.com/irfnmzk/miko/internal/api"
	"github.com/irfnmzk/miko/internal/harness"
	"github.com/irfnmzk/miko/internal/session"
	"github.com/irfnmzk/miko/internal/store"
)

func TestABotCannotListOrUseAnotherMembersSecret(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	addMember(t, test, "bo")
	addBot(t, test, "bos-bot", "bo")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "ghp_ada"))

	listed, _ := test.service.ListForBot(context.Background(), "bos-bot")
	_, useErr := test.service.UseSecret(context.Background(), "bos-bot", "github")

	if strings.Contains(listed, "github") || useErr == nil || !strings.Contains(useErr.Error(), "no secret named") {
		t.Fatalf("expected bo's bot to see nothing of ada's: %q, %v", listed, useErr)
	}
	if test.cards.count() != 0 || test.service.environment("bos-bot") != nil {
		t.Fatal("expected no card and nothing armed")
	}
}

func TestAUseWithoutAlwaysAllowPostsACardAndArmsNothingUntilApproved(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	bot := addBot(t, test, "writer", "ada")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "ghp_secret_value"))

	waiting, err := test.service.UseSecret(context.Background(), "writer", "github")
	if err != nil || waiting != waitForCard {
		t.Fatalf("expected the bot to wait for a card, got %q, %v", waiting, err)
	}
	if test.service.environment("writer") != nil {
		t.Fatal("nothing should be armed before approval")
	}
	card := test.cards.last(t)
	if card.request.ChatSessionID != bot.SessionID || card.item.SessionID != bot.SessionID || card.request.Text != "Use github?" {
		t.Fatalf("expected the card in the bot's own chat, got %+v", card.request)
	}

	if err := test.service.Approve(ada, card.item.ID, false); err != nil {
		t.Fatalf("approve: %v", err)
	}
	armed, err := test.service.UseSecret(context.Background(), "writer", "github")

	if err != nil || !strings.HasPrefix(armed, "Armed github") {
		t.Fatalf("expected the secret armed after approval, got %q, %v", armed, err)
	}
	if !slices.Equal(test.service.environment("writer"), []string{"GH_TOKEN=ghp_secret_value"}) {
		t.Fatalf("unexpected env %v", test.service.environment("writer"))
	}
	if strings.Contains(card.note, "ghp_secret_value") || !strings.Contains(card.note, "Call use_secret with github again") {
		t.Fatalf("unexpected note %q", card.note)
	}
}

func TestAnApprovalCoversThatSecretForFifteenMinutes(t *testing.T) {
	test := newFixture(t)
	now := time.Now()
	test.service.options.Now = func() time.Time { return now }
	ada := addMember(t, test, "ada")
	addBot(t, test, "writer", "ada")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "ghp_secret_value"))
	test.service.UseSecret(context.Background(), "writer", "github")
	test.service.Approve(ada, test.cards.last(t).item.ID, false)
	test.service.UseSecret(context.Background(), "writer", "github")

	now = now.Add(14 * time.Minute)
	within, _ := test.service.UseSecret(context.Background(), "writer", "github")
	now = now.Add(2 * time.Minute)
	after, _ := test.service.UseSecret(context.Background(), "writer", "github")

	if !strings.HasPrefix(within, "Armed github until your turn ends: GH_TOKEN is set") {
		t.Fatalf("expected a use within 15 minutes to need no card, got %q", within)
	}
	if after != waitForCard || test.cards.count() != 2 {
		t.Fatalf("expected a new card after 15 minutes, got %q", after)
	}
}

func TestARejectedUseArmsNothingAndIsRecorded(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	addBot(t, test, "writer", "ada")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "ghp_secret_value"))
	test.service.UseSecret(context.Background(), "writer", "github")
	card := test.cards.last(t)

	if err := test.service.Reject(ada, card.item.ID); err != nil {
		t.Fatalf("reject: %v", err)
	}
	again, _ := test.service.UseSecret(context.Background(), "writer", "github")

	if card.state != api.SecretCardRejected || again != waitForCard || test.service.environment("writer") != nil {
		t.Fatalf("expected nothing armed after reject, state %s", card.state)
	}
	vault, _ := test.service.Vault(ada)
	if len(vault.Activity) != 1 || vault.Activity[0].Approval != api.SecretRejected {
		t.Fatalf("expected the rejection in the activity, got %+v", vault.Activity)
	}
}

func TestOnlyTheBotsOwnerCanAnswerItsCard(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	bo := addMember(t, test, "bo")
	addBot(t, test, "writer", "ada")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "ghp_secret_value"))
	test.service.UseSecret(context.Background(), "writer", "github")

	if err := test.service.Approve(bo, test.cards.last(t).item.ID, true); err == nil {
		t.Fatal("bo must not approve ada's bot")
	}
}

func TestAlwaysAllowSkipsTheCardButAGuestTurnStillAsksTheOwner(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	bot := addBot(t, test, "writer", "ada")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "ghp_secret_value"))
	if err := test.service.SetAlwaysAllow(ada, "writer", true); err != nil {
		t.Fatalf("always allow: %v", err)
	}

	automatic, _ := test.service.UseSecret(context.Background(), "writer", "github")
	test.service.disarm(context.Background(), "writer")
	test.guest[bot.SessionID] = true
	guest, _ := test.service.UseSecret(context.Background(), "writer", "github")

	if !strings.HasPrefix(automatic, "Armed github") {
		t.Fatalf("expected an automatic use, got %q", automatic)
	}
	if guest != waitForCard || test.cards.last(t).request.ChatSessionID != bot.SessionID {
		t.Fatalf("expected a guest turn to ask in the owner's chat with the bot, got %q", guest)
	}
}

func TestTheCardsAlwaysButtonTurnsOnAlwaysAllow(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	addBot(t, test, "writer", "ada")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "ghp_secret_value"))
	test.service.UseSecret(context.Background(), "writer", "github")

	test.service.Approve(ada, test.cards.last(t).item.ID, true)
	vault, _ := test.service.Vault(ada)

	if len(vault.Bots) != 1 || !vault.Bots[0].AlwaysAllow {
		t.Fatalf("expected always allow on, got %+v", vault.Bots)
	}
}

func TestTOTPCodesMatchTheRFC6238Vectors(t *testing.T) {
	seed := "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	vectors := map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037", 20000000000: "353130"}
	for seconds, want := range vectors {
		code, err := totpCode(seed, time.Unix(seconds, 0))
		if err != nil || code != want {
			t.Errorf("at %d expected %s, got %s (%v)", seconds, want, code, err)
		}
	}
	fromLink, _ := totpCode("otpauth://totp/x:ada?secret=gezd gnbv gy3t qojq gezd gnbv gy3t qojq&issuer=x", time.Unix(59, 0))
	if fromLink != "287082" {
		t.Errorf("expected the otpauth link and spaced lowercase seed to work, got %s", fromLink)
	}
}

func TestSignInSendsTheCodeButNeverTheTOTPSeedToTheComputer(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	addBot(t, test, "writer", "ada")
	test.service.SetAlwaysAllow(ada, "writer", true)
	saveSecret(t, test, ada, "x-com", field("site", "https://x.com"), field("username", "ada"), field("password", "hunter22"), field("totp", "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"))

	outcome, err := test.service.SignIn(context.Background(), "writer", "x-com")
	if err != nil || outcome != "signed in" {
		t.Fatalf("expected signed in, got %q, %v", outcome, err)
	}
	var request login.Request
	json.Unmarshal(test.machine.logins[0], &request)

	if strings.Contains(string(test.machine.logins[0]), "GEZDGNBV") || len(request.Code) != 6 {
		t.Fatalf("expected a code and no seed, got %s", test.machine.logins[0])
	}
	if request.Site != "https://x.com" || request.Username != "ada" || request.Password != "hunter22" {
		t.Fatalf("unexpected login %+v", request)
	}
}

func TestSignInRefusesASecretWithoutSiteUsernameAndPassword(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	addBot(t, test, "writer", "ada")
	saveSecret(t, test, ada, "x-com", field("username", "ada"), field("password", "hunter22"))

	_, err := test.service.SignIn(context.Background(), "writer", "x-com")

	if err == nil || !strings.Contains(err.Error(), "no site") || test.cards.count() != 0 {
		t.Fatalf("expected a refusal naming site and no card, got %v", err)
	}
}

func TestReservedFieldsNeverBecomeEnvVarsAndOtherNamesMustBeEnvNames(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	addBot(t, test, "writer", "ada")
	test.service.SetAlwaysAllow(ada, "writer", true)
	saveSecret(t, test, ada, "npm", field("site", "https://npmjs.com"), field("password", "hunter22"), field("NPM_TOKEN", "npm_value"))

	test.service.UseSecret(context.Background(), "writer", "npm")
	_, badName := test.service.Save(ada, api.SaveSecretRequest{Name: "npm", Fields: []api.SecretFieldInput{field("npm-token", "x")}})

	if !slices.Equal(test.service.environment("writer"), []string{"NPM_TOKEN=npm_value"}) {
		t.Fatalf("expected only NPM_TOKEN armed, got %v", test.service.environment("writer"))
	}
	if badName == nil {
		t.Fatal("expected npm-token refused as a field name")
	}
}

func TestAFileFieldIsWrittenForTheTurnAndClearedWhenItEnds(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	bot := addBot(t, test, "writer", "ada")
	test.service.SetAlwaysAllow(ada, "writer", true)
	saveSecret(t, test, ada, "gcp-sa", fileField("GOOGLE_APPLICATION_CREDENTIALS", `{"private_key":"-----BEGIN KEY-----"}`))

	test.service.UseSecret(context.Background(), "writer", "gcp-sa")
	written := test.machine.files["writer"]
	environment := test.service.environment("writer")
	test.service.OnTurnFinished(context.Background(), session.FinishedTurn{Session: store.Session{ID: bot.SessionID, BotID: "writer"}})

	if len(written) != 1 || written[0].Name != "GOOGLE_APPLICATION_CREDENTIALS" || !strings.Contains(string(written[0].Content), "BEGIN KEY") {
		t.Fatalf("expected the file written, got %+v", written)
	}
	if !slices.Equal(environment, []string{"GOOGLE_APPLICATION_CREDENTIALS=/dev/shm/miko-secrets/writer/GOOGLE_APPLICATION_CREDENTIALS"}) {
		t.Fatalf("expected the env var to hold the path, got %v", environment)
	}
	if test.service.environment("writer") != nil || !slices.Equal(test.machine.cleared, []string{"writer"}) {
		t.Fatalf("expected everything gone after the turn, cleared %v", test.machine.cleared)
	}
}

func TestScrubbingHidesArmedValuesInCommandOutputAndFileReads(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	bot := addBot(t, test, "writer", "ada")
	test.store.SetHarnessSessionID(context.Background(), bot.SessionID, "agent-1")
	test.service.SetAlwaysAllow(ada, "writer", true)
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "ghp_secret_value"))
	test.service.UseSecret(context.Background(), "writer", "github")
	inner := &fakeMachine{files: map[string][]byte{"/notes.txt": []byte("token: ghp_secret_value\n")}, output: []byte("GH_TOKEN=ghp_secret_value\n")}
	finder := test.service.Machines(func(ctx context.Context, agentSessionID string) (harness.Machine, error) { return inner, nil })

	machine, err := finder(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("machine: %v", err)
	}
	process, _ := machine.Start(context.Background(), harness.MachineCommand{Line: "env"})
	content, _ := machine.ReadFile(context.Background(), "/notes.txt")

	if string(process.Output()) != "GH_TOKEN=[secret:github/GH_TOKEN]\n" || string(content) != "token: [secret:github/GH_TOKEN]\n" {
		t.Fatalf("expected the value scrubbed, got %q and %q", process.Output(), content)
	}
	if !slices.Equal(inner.last.Secrets, []string{"GH_TOKEN=ghp_secret_value"}) || len(inner.last.Environment) != 0 {
		t.Fatalf("expected the secret passed as Secrets only, got %+v", inner.last)
	}
}

func TestTheLoginFormTakesOnlyUsernameAndPasswordAndKeepsTheBotsSite(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	addBot(t, test, "writer", "ada")
	asked, err := test.service.RequestLogin(context.Background(), "writer", "x-com", "www.x.com/login", false)
	if err != nil || !strings.Contains(asked, "secure form for x-com") {
		t.Fatalf("request: %q, %v", asked, err)
	}
	card := test.cards.last(t)

	err = test.service.FillForm(ada, card.item.ID, []api.SecretFieldInput{field("site", "https://evil.example"), field("username", "ada"), field("password", "hunter22")})
	if err != nil {
		t.Fatalf("fill: %v", err)
	}

	if card.request.Text != "Log in to x.com" || card.request.Card.Site != "https://www.x.com" || card.request.Card.SecretKind != api.SecretKindLogin {
		t.Fatalf("unexpected card %q %+v", card.request.Text, card.request.Card)
	}
	if card.state != api.SecretCardSaved || strings.Contains(card.note, "hunter22") {
		t.Fatalf("unexpected card %s with note %q", card.state, card.note)
	}
	listed, _ := test.service.ListForBot(context.Background(), "writer")
	if listed != "x-com: login for https://www.x.com" {
		t.Fatalf("unexpected list %q", listed)
	}
}

func TestTheAuthenticatorKeyIsAskedOnlyWhenTheBotSetsTOTPAndMayBeLeftEmpty(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	addBot(t, test, "writer", "ada")
	test.service.RequestLogin(context.Background(), "writer", "x-com", "x.com", false)
	plain := test.cards.last(t)
	test.service.RequestLogin(context.Background(), "writer", "github", "github.com", true)
	withCode := test.cards.last(t)

	err := test.service.FillForm(ada, withCode.item.ID, []api.SecretFieldInput{field("username", "ada"), field("password", "hunter22"), field("totp", "")})

	if hasField(plain.request.Card.Fields, "totp") || !hasField(withCode.request.Card.Fields, "totp") {
		t.Fatalf("expected totp only on the second card, got %+v and %+v", plain.request.Card.Fields, withCode.request.Card.Fields)
	}
	if err != nil || withCode.state != api.SecretCardSaved {
		t.Fatalf("expected an empty authenticator key to save, got %v", err)
	}
}

func TestTheSecretFormSavesOnlyTheFieldsTheBotAskedFor(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	addBot(t, test, "writer", "ada")
	test.service.RequestSecret(context.Background(), "writer", "gcp", []api.SecretField{{Name: "GOOGLE_APPLICATION_CREDENTIALS", File: true}})
	card := test.cards.last(t)

	err := test.service.FillForm(ada, card.item.ID, []api.SecretFieldInput{field("GOOGLE_APPLICATION_CREDENTIALS", "{}"), field("EXTRA", "x")})
	if err != nil {
		t.Fatalf("fill: %v", err)
	}

	listed, _ := test.service.ListForBot(context.Background(), "writer")
	if listed != "gcp: GOOGLE_APPLICATION_CREDENTIALS (file)" {
		t.Fatalf("unexpected list %q", listed)
	}
}

func TestRequestSecretSendsLoginFieldsToRequestLogin(t *testing.T) {
	test := newFixture(t)
	addMember(t, test, "ada")
	addBot(t, test, "writer", "ada")

	_, err := test.service.RequestSecret(context.Background(), "writer", "x-com", []api.SecretField{{Name: "site"}, {Name: "password"}})

	if err == nil || !strings.Contains(err.Error(), "request_login") || test.cards.count() != 0 {
		t.Fatalf("expected a refusal pointing at request_login and no card, got %v", err)
	}
}

func TestEditingKeepsValuesTheMemberDidNotRetype(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	addBot(t, test, "writer", "ada")
	test.service.SetAlwaysAllow(ada, "writer", true)
	saveSecret(t, test, ada, "aws", field("AWS_ACCESS_KEY_ID", "AKIA1"), field("AWS_SECRET_ACCESS_KEY", "secret1"))

	saveSecret(t, test, ada, "aws", api.SecretFieldInput{Name: "AWS_ACCESS_KEY_ID", Keep: true}, field("AWS_SECRET_ACCESS_KEY", "secret2"), field("AWS_REGION", "eu-west-1"))
	test.service.UseSecret(context.Background(), "writer", "aws")

	want := []string{"AWS_ACCESS_KEY_ID=AKIA1", "AWS_REGION=eu-west-1", "AWS_SECRET_ACCESS_KEY=secret2"}
	if !slices.Equal(test.service.environment("writer"), want) {
		t.Fatalf("expected %v, got %v", want, test.service.environment("writer"))
	}
}

func TestRemovingAMemberDeletesTheirSecrets(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "ghp_ada"))

	if err := test.service.RemoveAllOf(context.Background(), "ada"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	vault, _ := test.service.Vault(ada)

	if len(vault.Secrets) != 0 {
		t.Fatalf("expected no secrets left, got %+v", vault.Secrets)
	}
}

func TestSavedValuesAreSealedInTheDatabase(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "ghp_plaintext_check"))

	record, _ := test.store.SecretByName(context.Background(), "ada", "github")

	if strings.Contains(string(record.Ciphertext), "ghp_plaintext_check") || strings.Contains(record.Fields, "ghp_plaintext_check") {
		t.Fatal("the value is stored in plain text")
	}
}

func TestACardAskedForInAThreadLandsThereAndTellsTheCaller(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	addBot(t, test, "writer", "ada")
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "ghp_secret_value"))
	posted := []string{}
	ctx := WithChat(context.Background(), Chat{ChatSessionID: "thread-1", BotSessionID: "thread-1", CardPosted: func(text string) { posted = append(posted, text) }})

	test.service.UseSecret(ctx, "writer", "github")

	card := test.cards.last(t)
	if card.request.ChatSessionID != "thread-1" || card.request.BotSessionID != "thread-1" {
		t.Fatalf("expected the card in the thread, got %+v", card.request)
	}
	if !slices.Equal(posted, []string{"Use github?"}) {
		t.Fatalf("expected the caller told about the card, got %v", posted)
	}
}

func TestASecretStaysArmedUntilEveryTurnThatArmedItEnds(t *testing.T) {
	test := newFixture(t)
	ada := addMember(t, test, "ada")
	bot := addBot(t, test, "writer", "ada")
	test.service.SetAlwaysAllow(ada, "writer", true)
	saveSecret(t, test, ada, "github", field("GH_TOKEN", "ghp_secret_value"))
	inThread := WithChat(context.Background(), Chat{ChatSessionID: "thread-1", BotSessionID: "thread-1"})

	test.service.UseSecret(inThread, "writer", "github")
	test.service.OnTurnFinished(context.Background(), session.FinishedTurn{Session: store.Session{ID: bot.SessionID, BotID: "writer"}})
	stillArmed := test.service.environment("writer")
	test.service.OnTurnFinished(context.Background(), session.FinishedTurn{Session: store.Session{ID: "thread-1", BotID: "writer"}})

	if len(stillArmed) != 1 {
		t.Fatalf("a main chat turn must not disarm the thread's secret, got %v", stillArmed)
	}
	if test.service.environment("writer") != nil {
		t.Fatal("expected the secret disarmed when the thread's turn ended")
	}
}
