//go:build desktop

package desktop

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/irfnmzk/miko/internal/console"
)

func newUpdateChecker(opened *shell, install installation) *updateChecker {
	return &updateChecker{
		running: runningVersion(),
		install: install,
		fetch:   fetchLatestRelease(http.DefaultClient, latestReleaseURL),
		file:    opened.file,
		now:     time.Now,
		found:   opened.offerUpdate,
	}
}

func newUpdateInstaller(home string, install installation) *updateInstaller {
	return &updateInstaller{
		client:   http.DefaultClient,
		folder:   filepath.Join(home, updatesFolderName),
		install:  install,
		runSetup: runSilentSetup,
	}
}

func runningVersion() string {
	info, found := debug.ReadBuildInfo()
	if !found {
		return ""
	}
	return info.Main.Version
}

func thisInstallation() installation {
	return installationOf(installationFacts{
		executable:  runningExecutable(),
		system:      runtime.GOOS,
		arch:        runtime.GOARCH,
		setupFolder: setupFolder(),
		read:        os.ReadFile,
		writable:    folderWritable,
	})
}

func runningExecutable() string {
	executable, err := os.Executable()
	if err != nil {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return executable
	}
	return resolved
}

func setupFolder() string {
	localAppData := os.Getenv("LOCALAPPDATA")
	if runtime.GOOS != "windows" || localAppData == "" {
		return ""
	}
	return filepath.Join(localAppData, "Programs", "miko")
}

func folderWritable(folder string) bool {
	probe, err := os.CreateTemp(folder, ".miko-write-check-*")
	if err != nil {
		return false
	}
	probe.Close()
	os.Remove(probe.Name())
	return true
}

func runSilentSetup(ctx context.Context, setup string) error {
	command := exec.CommandContext(ctx, setup, "/S")
	console.HideWindow(command)
	if err := command.Run(); err != nil {
		return fmt.Errorf("run the miko setup: %w", err)
	}
	return nil
}
