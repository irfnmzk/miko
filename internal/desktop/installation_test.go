package desktop

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
)

func readOnly(files map[string]string) fileReader {
	return func(path string) ([]byte, error) {
		content, found := files[filepath.Clean(path)]
		if !found {
			return nil, fs.ErrNotExist
		}
		return []byte(content), nil
	}
}

func everyFolderWritable(string) bool { return true }

func noFolderWritable(string) bool { return false }

func linuxInstall(executable string, files map[string]string, writable func(string) bool) installation {
	return installationOf(installationFacts{executable: executable, system: "linux", arch: "amd64", read: readOnly(files), writable: writable})
}

func windowsInstall(executable string, files map[string]string) installation {
	return installationOf(installationFacts{
		executable:  executable,
		system:      "windows",
		arch:        "amd64",
		setupFolder: "/local/Programs/miko",
		read:        readOnly(files),
		writable:    everyFolderWritable,
	})
}

func assertDownload(t *testing.T, install installation, want string) {
	t.Helper()
	got := install.downloadURL("v1.4.0")
	if got != releaseDownloadPrefix+want {
		t.Fatalf("download %q, want %q", got, releaseDownloadPrefix+want)
	}
}

func assertUpdatedBy(t *testing.T, install installation, want string) {
	t.Helper()
	if got := install.updatedBy(); got != want {
		t.Fatalf("updated by %q, want %q", got, want)
	}
}

func TestADebInstallDownloadsTheNewDebAndUpdatesFromTheSystem(t *testing.T) {
	install := linuxInstall("/usr/bin/miko-desktop", map[string]string{"/usr/share/miko-desktop/installed-by": "deb\n"}, noFolderWritable)

	assertDownload(t, install, "v1.4.0/miko-desktop_1.4.0_amd64.deb")
	assertUpdatedBy(t, install, updatedBySystem)
}

func TestAnRPMInstallDownloadsTheNewRPMAndUpdatesFromTheSystem(t *testing.T) {
	install := linuxInstall("/usr/bin/miko-desktop", map[string]string{"/usr/share/miko-desktop/installed-by": "rpm\n"}, noFolderWritable)

	assertDownload(t, install, "v1.4.0/miko-desktop-1.4.0.x86_64.rpm")
	assertUpdatedBy(t, install, updatedBySystem)
}

func TestALinuxBinaryInAWritableFolderUpdatesItself(t *testing.T) {
	install := linuxInstall("/home/someone/.local/bin/miko-desktop", nil, everyFolderWritable)

	assertDownload(t, install, "v1.4.0/miko-desktop-linux-amd64.tar.gz")
	assertUpdatedBy(t, install, updatedByApp)
}

func TestALinuxBinaryInAReadOnlyFolderOnlyOffersTheDownload(t *testing.T) {
	install := linuxInstall("/usr/local/bin/miko-desktop", nil, noFolderWritable)

	assertDownload(t, install, "v1.4.0/miko-desktop-linux-amd64.tar.gz")
	assertUpdatedBy(t, install, "")
}

func TestAWindowsSetupInstallUpdatesWithTheNewSetup(t *testing.T) {
	install := windowsInstall("/local/Programs/miko/miko.exe", map[string]string{"/local/Programs/miko/installed-by": "setup"})

	assertDownload(t, install, "v1.4.0/miko-setup-windows-amd64.exe")
	assertUpdatedBy(t, install, updatedByApp)
}

func TestAnInstallScriptCopyUpdatesWithTheSetupBecauseItSharesTheFolder(t *testing.T) {
	install := windowsInstall("/local/Programs/miko/miko.exe", nil)

	assertDownload(t, install, "v1.4.0/miko-setup-windows-amd64.exe")
	assertUpdatedBy(t, install, updatedByApp)
}

func TestAWindowsProgramElsewhereOnlyOffersThePlainProgram(t *testing.T) {
	install := windowsInstall("/downloads/miko-desktop-windows-amd64.exe", nil)

	assertDownload(t, install, "v1.4.0/miko-desktop-windows-amd64.exe")
	assertUpdatedBy(t, install, "")
}

func TestAnUnknownInstallNoteIsIgnored(t *testing.T) {
	install := linuxInstall("/usr/bin/miko-desktop", map[string]string{"/usr/share/miko-desktop/installed-by": "snap"}, noFolderWritable)

	if install.installedBy != "" {
		t.Fatalf("installed by %q, want nothing", install.installedBy)
	}
}

func TestASystemWithNoReleaseBuildGetsNoDownloadOrUpdate(t *testing.T) {
	for _, install := range []installation{
		{system: "linux", arch: "arm64", folderWritable: true},
		{system: "darwin", arch: "amd64", folderWritable: true},
		{},
	} {
		if got := install.downloadURL("v1.4.0"); got != "" {
			t.Fatalf("%+v downloads %q, want nothing", install, got)
		}
		if got := install.updatedBy(); got != "" {
			t.Fatalf("%+v updated by %q, want nothing", install, got)
		}
	}
}

func TestAnUnreadableInstallNoteCountsAsNone(t *testing.T) {
	failing := func(string) ([]byte, error) { return nil, errors.New("permission denied") }

	if got := installedBy("/usr/bin/miko-desktop", failing); got != "" {
		t.Fatalf("installed by %q, want nothing", got)
	}
}
