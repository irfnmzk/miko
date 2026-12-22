package desktop

import (
	"fmt"
	"path/filepath"
	"strings"
)

const (
	releaseDownloadPrefix = "https://github.com/irfnmzk/miko/releases/download/"
	installedByFile       = "installed-by"
	installedByDeb        = "deb"
	installedByRPM        = "rpm"
	installedBySetup      = "setup"
	updatedByApp          = "app"
	updatedBySystem       = "system"
)

type installation struct {
	system         string
	arch           string
	executable     string
	installedBy    string
	inSetupFolder  bool
	folderWritable bool
}

type fileReader func(path string) ([]byte, error)

type installationFacts struct {
	executable  string
	system      string
	arch        string
	setupFolder string
	read        fileReader
	writable    func(folder string) bool
}

func installationOf(facts installationFacts) installation {
	install := installation{
		system:      facts.system,
		arch:        facts.arch,
		executable:  facts.executable,
		installedBy: installedBy(facts.executable, facts.read),
	}
	if facts.executable == "" {
		return install
	}
	folder := filepath.Dir(facts.executable)
	install.inSetupFolder = facts.setupFolder != "" && strings.EqualFold(filepath.Clean(folder), filepath.Clean(facts.setupFolder))
	install.folderWritable = facts.writable != nil && facts.writable(folder)
	return install
}

func installedBy(executable string, read fileReader) string {
	if executable == "" {
		return ""
	}
	folder := filepath.Dir(executable)
	notes := []string{
		filepath.Join(folder, installedByFile),
		filepath.Join(folder, "..", "share", "miko-desktop", installedByFile),
	}
	for _, note := range notes {
		content, err := read(note)
		if err != nil {
			continue
		}
		switch method := strings.TrimSpace(string(content)); method {
		case installedByDeb, installedByRPM, installedBySetup:
			return method
		}
	}
	return ""
}

func (install installation) usesSetup() bool {
	return install.system == "windows" && (install.installedBy == installedBySetup || install.inSetupFolder)
}

func (install installation) fromPackage() bool {
	return install.installedBy == installedByDeb || install.installedBy == installedByRPM
}

func (install installation) updatedBy() string {
	if install.arch != "amd64" {
		return ""
	}
	if install.usesSetup() {
		return updatedByApp
	}
	if install.system != "linux" {
		return ""
	}
	if install.fromPackage() {
		return updatedBySystem
	}
	if install.folderWritable {
		return updatedByApp
	}
	return ""
}

func (install installation) downloadURL(version string) string {
	file := install.releaseFile(strings.TrimPrefix(version, "v"))
	if file == "" {
		return ""
	}
	return releaseDownloadPrefix + version + "/" + file
}

func (install installation) releaseFile(number string) string {
	if install.arch != "amd64" {
		return ""
	}
	switch install.system {
	case "linux":
		return linuxReleaseFile(install.installedBy, number)
	case "windows":
		return install.windowsReleaseFile()
	}
	return ""
}

func linuxReleaseFile(method string, number string) string {
	switch method {
	case installedByDeb:
		return fmt.Sprintf("miko-desktop_%s_amd64.deb", number)
	case installedByRPM:
		return fmt.Sprintf("miko-desktop-%s.x86_64.rpm", number)
	}
	return "miko-desktop-linux-amd64.tar.gz"
}

func (install installation) windowsReleaseFile() string {
	if install.usesSetup() {
		return "miko-setup-windows-amd64.exe"
	}
	return "miko-desktop-windows-amd64.exe"
}
