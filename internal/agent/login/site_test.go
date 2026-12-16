package login

import "testing"

func TestTheLoginIsTypedOnlyOnTheSecretsSiteOrItsSubdomains(t *testing.T) {
	host := siteHost("https://www.x.com/login")
	cases := map[string]bool{
		"https://x.com/i/flow/login":  true,
		"https://login.x.com/":        true,
		"https://X.COM/":              true,
		"https://x.com.evil.io/login": false,
		"https://evilx.com/":          false,
		"http://x.com/login":          false,
		"https://twitter.com/login":   false,
		"javascript:alert(1)":         false,
	}
	for pageURL, want := range cases {
		if onSite(pageURL, host) != want {
			t.Errorf("onSite(%q) should be %v", pageURL, want)
		}
	}
}

func TestAnUnreadableSiteMatchesNoPage(t *testing.T) {
	if onSite("https://x.com/", siteHost("::not a url")) {
		t.Fatal("an unreadable site must match nothing")
	}
}

func TestTheLastStepSaysWhetherTheSignInWorked(t *testing.T) {
	cases := []struct {
		done   progress
		fields pageFields
		want   string
	}{
		{progress{}, pageFields{}, "not signed in: no sign-in fields"},
		{progress{username: true, password: true}, pageFields{Password: true}, "not signed in: the page still asks for the password"},
		{progress{username: true}, pageFields{}, "not signed in: the page did not ask for a password"},
		{progress{username: true, password: true}, pageFields{}, "signed in"},
	}
	for _, each := range cases {
		got := finalOutcome(each.done, each.fields)
		if len(got) < len(each.want) || got[:len(each.want)] != each.want {
			t.Errorf("expected %q, got %q", each.want, got)
		}
	}
}
