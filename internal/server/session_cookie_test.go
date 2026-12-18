package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEachWorkspaceHasItsOwnSessionCookie(t *testing.T) {
	first := SessionCookieName("/home/me/.miko")
	second := SessionCookieName("/home/me/Documents/miko/.dev")
	if first == second || first == legacySessionCookie {
		t.Fatalf("names = %q and %q", first, second)
	}
}

func TestTheSessionCookieIsReadUnderTheWorkspacesOwnNameFirst(t *testing.T) {
	cookie := newSessionCookie("miko_session_abcd1234")
	request := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	request.AddCookie(&http.Cookie{Name: legacySessionCookie, Value: "old"})
	request.AddCookie(&http.Cookie{Name: "miko_session_abcd1234", Value: "mine"})

	token, legacy := cookie.read(request)

	if token != "mine" || legacy {
		t.Fatalf("token = %q, legacy %v", token, legacy)
	}
}

func TestASignInFromBeforeTheRenameStillWorks(t *testing.T) {
	cookie := newSessionCookie("miko_session_abcd1234")
	request := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	request.AddCookie(&http.Cookie{Name: legacySessionCookie, Value: "old"})

	token, legacy := cookie.read(request)

	if token != "old" || !legacy {
		t.Fatalf("token = %q, legacy %v", token, legacy)
	}
}

func TestSigningOutClearsBothCookieNames(t *testing.T) {
	recorder := httptest.NewRecorder()
	newSessionCookie("miko_session_abcd1234").clear(recorder, httptest.NewRequest(http.MethodPost, "/api/auth/sign-out", nil))
	cleared := map[string]bool{}
	for _, set := range recorder.Result().Cookies() {
		cleared[set.Name] = set.MaxAge < 0
	}
	if !cleared["miko_session_abcd1234"] || !cleared[legacySessionCookie] {
		t.Fatalf("cleared = %v", cleared)
	}
}
