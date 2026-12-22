package desktop

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	latestReleaseURL    = "https://api.github.com/repos/irfnmzk/miko/releases/latest"
	releasePagePrefix   = "https://github.com/irfnmzk/miko/releases/tag/"
	updateCheckInterval = 24 * time.Hour
	updateCheckTick     = time.Hour
	updateCheckTimeout  = 15 * time.Second
	releaseBodyLimit    = 1 << 20
)

type availableUpdate struct {
	Version   string `json:"version"`
	Page      string `json:"page"`
	Download  string `json:"download,omitempty"`
	UpdatedBy string `json:"updatedBy,omitempty"`
	Progress  string `json:"progress,omitempty"`
	Problem   string `json:"problem,omitempty"`
}

type savedUpdateCheck struct {
	CheckedAt time.Time        `json:"checkedAt"`
	Latest    *availableUpdate `json:"latest,omitempty"`
}

type releaseFetcher func(ctx context.Context) (availableUpdate, error)

type updateChecker struct {
	running string
	install installation
	fetch   releaseFetcher
	file    *savedFile
	now     func() time.Time
	found   func(update availableUpdate)
}

func (checker *updateChecker) watch(ctx context.Context) {
	if _, release := releaseNumbers(checker.running); !release {
		return
	}
	ticker := time.NewTicker(updateCheckTick)
	defer ticker.Stop()
	for {
		checker.checkWhenDue(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (checker *updateChecker) checkWhenDue(ctx context.Context) {
	saved, err := checker.file.read()
	if err != nil {
		log.Printf("read the last update check: %v", err)
		return
	}
	if checker.now().Sub(saved.Updates.CheckedAt) < updateCheckInterval {
		checker.offer(saved.Updates.Latest)
		return
	}
	latest, err := checker.fetch(ctx)
	if err != nil {
		log.Printf("check for a new miko: %v", err)
		return
	}
	record := savedUpdateCheck{CheckedAt: checker.now(), Latest: &latest}
	if err := checker.file.update(func(saved *savedSettings) { saved.Updates = record }); err != nil {
		log.Printf("save the update check: %v", err)
	}
	checker.offer(&latest)
}

func (checker *updateChecker) offer(latest *availableUpdate) {
	if latest == nil || !newer(latest.Version, checker.running) {
		return
	}
	log.Printf("miko %s is available: %s", latest.Version, latest.Page)
	update := *latest
	update.Download = checker.install.downloadURL(update.Version)
	update.UpdatedBy = checker.install.updatedBy()
	checker.found(update)
}

func newer(candidate string, running string) bool {
	candidateNumbers, candidateIsRelease := releaseNumbers(candidate)
	runningNumbers, runningIsRelease := releaseNumbers(running)
	if !candidateIsRelease || !runningIsRelease {
		return false
	}
	for index := range candidateNumbers {
		if candidateNumbers[index] != runningNumbers[index] {
			return candidateNumbers[index] > runningNumbers[index]
		}
	}
	return false
}

func releaseNumbers(version string) ([3]int, bool) {
	var numbers [3]int
	digits, found := strings.CutPrefix(version, "v")
	if !found {
		return numbers, false
	}
	parts := strings.Split(digits, ".")
	if len(parts) != len(numbers) {
		return numbers, false
	}
	for index, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return numbers, false
		}
		numbers[index] = number
	}
	return numbers, true
}

func fetchLatestRelease(client *http.Client, address string) releaseFetcher {
	return func(ctx context.Context) (availableUpdate, error) {
		ctx, cancel := context.WithTimeout(ctx, updateCheckTimeout)
		defer cancel()
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
		if err != nil {
			return availableUpdate{}, fmt.Errorf("make release request: %w", err)
		}
		request.Header.Set("Accept", "application/vnd.github+json")
		request.Header.Set("User-Agent", "miko-desktop")
		response, err := client.Do(request)
		if err != nil {
			return availableUpdate{}, fmt.Errorf("fetch latest release: %w", err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return availableUpdate{}, fmt.Errorf("fetch latest release: %s", response.Status)
		}
		return readLatestRelease(io.LimitReader(response.Body, releaseBodyLimit))
	}
}

func readLatestRelease(body io.Reader) (availableUpdate, error) {
	var release struct {
		Tag string `json:"tag_name"`
	}
	if err := json.NewDecoder(body).Decode(&release); err != nil {
		return availableUpdate{}, fmt.Errorf("read latest release: %w", err)
	}
	return availableUpdate{Version: release.Tag, Page: releasePagePrefix + release.Tag}, nil
}
