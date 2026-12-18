package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestARouteTheHostingModeDoesNotAllowIsRefused(t *testing.T) {
	reached := false
	handler := allowedWhen(false, func(http.ResponseWriter, *http.Request) { reached = true })
	recorder := httptest.NewRecorder()
	handler(recorder, httptest.NewRequest(http.MethodPost, "/api/computers/standalone", nil))
	if reached || recorder.Code != http.StatusForbidden {
		t.Fatalf("reached = %v, status = %d; want false, 403", reached, recorder.Code)
	}
}

func TestARouteTheHostingModeAllowsRuns(t *testing.T) {
	reached := false
	handler := allowedWhen(true, func(http.ResponseWriter, *http.Request) { reached = true })
	handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/computers/standalone", nil))
	if !reached {
		t.Fatal("an allowed route didn't run")
	}
}
