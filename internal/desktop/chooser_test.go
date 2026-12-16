package desktop

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func newChooser(connected *string) *httptest.Server {
	files := fstest.MapFS{"index.html": {Data: []byte("<div id=root></div>")}}
	return httptest.NewServer(chooserHandler(files, chooserActions{
		runHere: func() error { return nil },
		connect: func(link string) error {
			if _, err := serverOfLink(link); err != nil {
				return err
			}
			*connected = link
			return nil
		},
	}))
}

func post(t *testing.T, server *httptest.Server, path string, body string, origin string) *http.Response {
	t.Helper()
	request, _ := http.NewRequest(http.MethodPost, server.URL+path, strings.NewReader(body))
	request.Header.Set("Origin", origin)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("post %s: %v", path, err)
	}
	response.Body.Close()
	return response
}

func TestTheStartPageAsksTheAppToChooseWhereMikoRuns(t *testing.T) {
	var connected string
	server := newChooser(&connected)
	defer server.Close()

	response, err := http.Get(server.URL + "/api/auth/status")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	var body strings.Builder
	buffer := make([]byte, 256)
	count, _ := response.Body.Read(buffer)
	body.Write(buffer[:count])
	response.Body.Close()

	if !strings.Contains(body.String(), `"desktopSetup":true`) {
		t.Fatalf("expected the start page to ask for a choice, got %s", body.String())
	}
}

func TestTheStartPageConnectsWithAPairingLink(t *testing.T) {
	var connected string
	server := newChooser(&connected)
	defer server.Close()
	link := "https://miko.example.ts.net/pair#code=abcdefghijklmnopqrstuv"

	response := post(t, server, "/api/desktop/connect", `{"link":"`+link+`"}`, server.URL)

	if response.StatusCode != http.StatusNoContent || connected != link {
		t.Fatalf("expected to connect with the link, got %d and %q", response.StatusCode, connected)
	}
	if bad := post(t, server, "/api/desktop/connect", `{"link":"not a link"}`, server.URL); bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected a bad link to be refused, got %d", bad.StatusCode)
	}
}

func TestOtherSitesCannotChooseForTheApp(t *testing.T) {
	var connected string
	server := newChooser(&connected)
	defer server.Close()

	response := post(t, server, "/api/desktop/connect", `{"link":"https://evil.example/pair#code=abcdefghijklmnopqrstuv"}`, "https://evil.example")

	if response.StatusCode != http.StatusForbidden || connected != "" {
		t.Fatalf("expected another site to be refused, got %d", response.StatusCode)
	}
}

func TestAFailedChoiceIsExplained(t *testing.T) {
	recorder := httptest.NewRecorder()
	finish(recorder, errors.New("docker is missing"))
	if recorder.Code != http.StatusBadRequest || !strings.Contains(recorder.Body.String(), "docker is missing") {
		t.Fatalf("expected the error in the answer, got %d %s", recorder.Code, recorder.Body.String())
	}
}
