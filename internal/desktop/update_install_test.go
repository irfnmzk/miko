package desktop

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func linuxArchive(t *testing.T, binary string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	zipped := gzip.NewWriter(&buffer)
	archive := tar.NewWriter(zipped)
	header := &tar.Header{Name: linuxArchiveBinary, Mode: 0o755, Size: int64(len(binary)), Typeflag: tar.TypeReg}
	if err := archive.WriteHeader(header); err != nil {
		t.Fatal(err)
	}
	if _, err := archive.Write([]byte(binary)); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zipped.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func sha256Hex(content []byte) string {
	digest := sha256.Sum256(content)
	return hex.EncodeToString(digest[:])
}

func releaseServer(t *testing.T, files map[string][]byte) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		content, found := files[strings.TrimPrefix(request.URL.Path, "/v1.4.0/")]
		if !found {
			http.NotFound(writer, request)
			return
		}
		writer.Write(content)
	}))
	t.Cleanup(server.Close)
	return server
}

func checksums(entries map[string][]byte) []byte {
	var lines strings.Builder
	for name, content := range entries {
		fmt.Fprintf(&lines, "%s  %s\n", sha256Hex(content), name)
	}
	return []byte(lines.String())
}

func TestALinuxUpdateReplacesTheRunningBinary(t *testing.T) {
	archive := linuxArchive(t, "new miko")
	server := releaseServer(t, map[string][]byte{
		"miko-desktop-linux-amd64.tar.gz": archive,
		checksumsFile:                     checksums(map[string][]byte{"miko-desktop-linux-amd64.tar.gz": archive}),
	})
	executable := filepath.Join(t.TempDir(), "miko-desktop")
	if err := os.WriteFile(executable, []byte("old miko"), 0o755); err != nil {
		t.Fatal(err)
	}
	installer := &updateInstaller{client: server.Client(), folder: t.TempDir(), install: installation{system: "linux", arch: "amd64", executable: executable}}

	err := installer.apply(context.Background(), availableUpdate{Version: "v1.4.0", Download: server.URL + "/v1.4.0/miko-desktop-linux-amd64.tar.gz"})

	if err != nil {
		t.Fatal(err)
	}
	content, _ := os.ReadFile(executable)
	if string(content) != "new miko" {
		t.Fatalf("binary holds %q, want the new miko", content)
	}
	if info, _ := os.Stat(executable); info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("binary mode %v, want executable", info.Mode())
	}
}

func TestADownloadThatDoesNotMatchTheChecksumIsNotInstalled(t *testing.T) {
	archive := linuxArchive(t, "tampered miko")
	server := releaseServer(t, map[string][]byte{
		"miko-desktop-linux-amd64.tar.gz": archive,
		checksumsFile:                     checksums(map[string][]byte{"miko-desktop-linux-amd64.tar.gz": []byte("something else")}),
	})
	executable := filepath.Join(t.TempDir(), "miko-desktop")
	if err := os.WriteFile(executable, []byte("old miko"), 0o755); err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	installer := &updateInstaller{client: server.Client(), folder: folder, install: installation{system: "linux", arch: "amd64", executable: executable}}

	err := installer.apply(context.Background(), availableUpdate{Version: "v1.4.0", Download: server.URL + "/v1.4.0/miko-desktop-linux-amd64.tar.gz"})

	if err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("error %v, want a checksum mismatch", err)
	}
	content, _ := os.ReadFile(executable)
	if string(content) != "old miko" {
		t.Fatalf("binary holds %q, want the old miko untouched", content)
	}
	if leftovers, _ := os.ReadDir(folder); len(leftovers) != 0 {
		t.Fatalf("left %d files in the updates folder, want none", len(leftovers))
	}
}

func TestAFileMissingFromTheChecksumsIsNotDownloaded(t *testing.T) {
	server := releaseServer(t, map[string][]byte{checksumsFile: []byte("abc  other-file\n")})
	installer := &updateInstaller{client: server.Client(), folder: t.TempDir(), install: installation{system: "linux", arch: "amd64", executable: "/x/miko-desktop"}}

	err := installer.apply(context.Background(), availableUpdate{Version: "v1.4.0", Download: server.URL + "/v1.4.0/miko-desktop-linux-amd64.tar.gz"})

	if err == nil || !strings.Contains(err.Error(), "not in the release checksums") {
		t.Fatalf("error %v, want the file missing from the checksums", err)
	}
}

func TestAWindowsUpdateRunsTheVerifiedSetup(t *testing.T) {
	setup := []byte("setup program")
	server := releaseServer(t, map[string][]byte{
		"miko-setup-windows-amd64.exe": setup,
		checksumsFile:                  checksums(map[string][]byte{"miko-setup-windows-amd64.exe": setup}),
	})
	var ran []byte
	installer := &updateInstaller{
		client:  server.Client(),
		folder:  t.TempDir(),
		install: installation{system: "windows", arch: "amd64", executable: "/programs/miko/miko.exe", installedBy: installedBySetup},
		runSetup: func(_ context.Context, path string) error {
			ran, _ = os.ReadFile(path)
			return nil
		},
	}

	err := installer.apply(context.Background(), availableUpdate{Version: "v1.4.0", Download: server.URL + "/v1.4.0/miko-setup-windows-amd64.exe"})

	if err != nil {
		t.Fatal(err)
	}
	if string(ran) != "setup program" {
		t.Fatalf("ran %q, want the downloaded setup", ran)
	}
}

func TestChecksumsAcceptTheBinaryMarker(t *testing.T) {
	got, err := checksumFor(strings.NewReader("ABC123 *miko.tar.gz\n"), "miko.tar.gz")

	if err != nil || got != "abc123" {
		t.Fatalf("checksum %q, %v; want abc123", got, err)
	}
}
