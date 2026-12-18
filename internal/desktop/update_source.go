//go:build desktop

package desktop

import (
	"net/http"
	"runtime/debug"
	"time"
)

func newUpdateChecker(opened *shell) *updateChecker {
	return &updateChecker{
		running: runningVersion(),
		fetch:   fetchLatestRelease(http.DefaultClient, latestReleaseURL),
		file:    opened.file,
		now:     time.Now,
		found:   opened.offerUpdate,
	}
}

func runningVersion() string {
	info, found := debug.ReadBuildInfo()
	if !found {
		return ""
	}
	return info.Main.Version
}
