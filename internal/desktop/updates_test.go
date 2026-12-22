package desktop

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeReleases struct {
	latest  availableUpdate
	failure error
	calls   int
}

func (releases *fakeReleases) fetch(context.Context) (availableUpdate, error) {
	releases.calls++
	return releases.latest, releases.failure
}

type checkerFixture struct {
	checker  *updateChecker
	releases *fakeReleases
	offered  []availableUpdate
	clock    time.Time
}

func newCheckerFixture(t *testing.T, running string, latest string) *checkerFixture {
	fixture := &checkerFixture{
		releases: &fakeReleases{latest: availableUpdate{Version: latest, Page: releasePagePrefix + latest}},
		clock:    time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC),
	}
	fixture.checker = &updateChecker{
		running: running,
		fetch:   fixture.releases.fetch,
		file:    &savedFile{home: t.TempDir()},
		now:     func() time.Time { return fixture.clock },
		found:   func(update availableUpdate) { fixture.offered = append(fixture.offered, update) },
	}
	return fixture
}

func TestANewerReleaseIsOfferedToTheWindow(t *testing.T) {
	fixture := newCheckerFixture(t, "v1.2.3", "v1.3.0")

	fixture.checker.check(context.Background())

	if len(fixture.offered) != 1 || fixture.offered[0].Version != "v1.3.0" {
		t.Fatalf("offered %+v, want v1.3.0", fixture.offered)
	}
}

func TestAnOfferedReleaseLinksTheFileThisInstallNeeds(t *testing.T) {
	fixture := newCheckerFixture(t, "v1.2.3", "v1.3.0")
	fixture.checker.install = installation{system: "linux", arch: "amd64", installedBy: installedByDeb}

	fixture.checker.check(context.Background())

	want := releaseDownloadPrefix + "v1.3.0/miko-desktop_1.3.0_amd64.deb"
	if len(fixture.offered) != 1 || fixture.offered[0].Download != want {
		t.Fatalf("offered %+v, want download %s", fixture.offered, want)
	}
}

func TestTheRunningReleaseIsNotOffered(t *testing.T) {
	fixture := newCheckerFixture(t, "v1.3.0", "v1.3.0")

	fixture.checker.check(context.Background())

	if len(fixture.offered) != 0 {
		t.Fatalf("offered %+v, want nothing", fixture.offered)
	}
}

func TestGitHubIsAskedAtEveryCheck(t *testing.T) {
	fixture := newCheckerFixture(t, "v1.2.3", "v1.3.0")

	fixture.checker.check(context.Background())
	fixture.releases.latest = availableUpdate{Version: "v1.4.0", Page: releasePagePrefix + "v1.4.0"}
	fixture.checker.check(context.Background())

	if fixture.releases.calls != 2 {
		t.Fatalf("fetched %d times, want every check to ask", fixture.releases.calls)
	}
	if len(fixture.offered) != 2 || fixture.offered[1].Version != "v1.4.0" {
		t.Fatalf("offered %+v, want the newest release from the second check", fixture.offered)
	}
}

func TestAnOfflineCheckOffersTheLastKnownRelease(t *testing.T) {
	fixture := newCheckerFixture(t, "v1.2.3", "v1.3.0")
	fixture.checker.check(context.Background())

	fixture.releases.failure = errors.New("offline")
	fixture.checker.check(context.Background())

	if len(fixture.offered) != 2 || fixture.offered[1].Version != "v1.3.0" {
		t.Fatalf("offered %+v, want the saved release offered again while offline", fixture.offered)
	}
}

func TestAFailedCheckIsTriedAgainNextTime(t *testing.T) {
	fixture := newCheckerFixture(t, "v1.2.3", "v1.3.0")
	fixture.releases.failure = errors.New("offline")

	fixture.checker.check(context.Background())
	fixture.releases.failure = nil
	fixture.checker.check(context.Background())

	if fixture.releases.calls != 2 || len(fixture.offered) != 1 {
		t.Fatalf("calls %d, offered %+v; want a second fetch that offers the release", fixture.releases.calls, fixture.offered)
	}
}

func TestADevelopmentBuildNeverChecks(t *testing.T) {
	for _, running := range []string{"", "(devel)", "v0.0.0-20261218090000-abcdef123456", "v1.2.3+dirty"} {
		fixture := newCheckerFixture(t, running, "v9.0.0")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		fixture.checker.watch(ctx)

		if fixture.releases.calls != 0 {
			t.Fatalf("running %q fetched releases", running)
		}
	}
}

func TestReleasesCompareByTheirNumbers(t *testing.T) {
	cases := []struct {
		candidate string
		running   string
		want      bool
	}{
		{"v1.10.0", "v1.9.9", true},
		{"v2.0.0", "v1.99.99", true},
		{"v1.0.1", "v1.0.0", true},
		{"v1.0.0", "v1.0.1", false},
		{"v1.0.0-rc.1", "v0.9.0", false},
		{"1.2.0", "v1.1.0", false},
	}
	for _, test := range cases {
		if got := newer(test.candidate, test.running); got != test.want {
			t.Errorf("newer(%q, %q) = %v, want %v", test.candidate, test.running, got, test.want)
		}
	}
}

func TestTheLatestReleaseLinksToItsOwnPageOnGitHub(t *testing.T) {
	latest, err := readLatestRelease(strings.NewReader(`{"tag_name":"v1.4.0","html_url":"https://example.com/elsewhere"}`))
	if err != nil {
		t.Fatal(err)
	}

	if latest.Version != "v1.4.0" || latest.Page != "https://github.com/irfnmzk/miko/releases/tag/v1.4.0" {
		t.Fatalf("latest = %+v", latest)
	}
}

func TestTheWindowHearsAboutAnAvailableUpdate(t *testing.T) {
	script := deviceStateScript(deviceState{Mode: modeLocal, Update: &availableUpdate{Version: "v1.4.0", Page: releasePagePrefix + "v1.4.0"}})

	if !strings.Contains(script, `"update":{"version":"v1.4.0"`) {
		t.Fatalf("script = %s", script)
	}
}

func TestTheLatestReleaseIsAskedOfGitHubsApi(t *testing.T) {
	var userAgent string
	releases := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		userAgent = request.Header.Get("User-Agent")
		writer.Write([]byte(`{"tag_name":"v1.5.0"}`))
	}))
	defer releases.Close()

	latest, err := fetchLatestRelease(releases.Client(), releases.URL)(context.Background())

	if err != nil || latest.Version != "v1.5.0" || userAgent == "" {
		t.Fatalf("latest = %+v, err = %v, user agent = %q", latest, err, userAgent)
	}
}

func TestAFailingReleaseAnswerIsAnError(t *testing.T) {
	releases := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		http.Error(writer, "rate limited", http.StatusForbidden)
	}))
	defer releases.Close()

	if _, err := fetchLatestRelease(releases.Client(), releases.URL)(context.Background()); err == nil {
		t.Fatal("expected an error for a 403")
	}
}
