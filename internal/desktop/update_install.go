package desktop

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	checksumsFile        = "checksums.txt"
	linuxArchiveBinary   = "miko-desktop"
	updateDownloadLimit  = 512 << 20
	checksumsBodyLimit   = 1 << 20
	updatesFolderName    = "updates"
	replacementExtension = ".new"
)

type setupRunner func(ctx context.Context, setup string) error

type updateInstaller struct {
	client   *http.Client
	folder   string
	install  installation
	runSetup setupRunner
}

func (installer *updateInstaller) apply(ctx context.Context, update availableUpdate) error {
	if update.Download == "" {
		return errors.New("no file to download for this install")
	}
	downloaded, err := installer.fetchVerified(ctx, update.Download)
	if err != nil {
		return err
	}
	defer os.Remove(downloaded)
	if installer.install.usesSetup() {
		return installer.runSetup(ctx, downloaded)
	}
	return replaceExecutable(downloaded, installer.install.executable)
}

func (installer *updateInstaller) fetchVerified(ctx context.Context, download string) (string, error) {
	name := path.Base(download)
	checksums := strings.TrimSuffix(download, name) + checksumsFile
	expected, err := installer.expectedChecksum(ctx, checksums, name)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(installer.folder, 0o700); err != nil {
		return "", fmt.Errorf("make the updates folder: %w", err)
	}
	destination := filepath.Join(installer.folder, name)
	actual, err := installer.download(ctx, download, destination)
	if err != nil {
		os.Remove(destination)
		return "", err
	}
	if actual != expected {
		os.Remove(destination)
		return "", fmt.Errorf("%s does not match the release checksum", name)
	}
	return destination, nil
}

func (installer *updateInstaller) expectedChecksum(ctx context.Context, address string, name string) (string, error) {
	body, err := installer.get(ctx, address)
	if err != nil {
		return "", fmt.Errorf("download the release checksums: %w", err)
	}
	defer body.Close()
	return checksumFor(io.LimitReader(body, checksumsBodyLimit), name)
}

func checksumFor(checksums io.Reader, name string) (string, error) {
	lines := bufio.NewScanner(checksums)
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name {
			return strings.ToLower(fields[0]), nil
		}
	}
	if err := lines.Err(); err != nil {
		return "", fmt.Errorf("read the release checksums: %w", err)
	}
	return "", fmt.Errorf("%s is not in the release checksums", name)
}

func (installer *updateInstaller) download(ctx context.Context, address string, destination string) (string, error) {
	body, err := installer.get(ctx, address)
	if err != nil {
		return "", fmt.Errorf("download %s: %w", path.Base(address), err)
	}
	defer body.Close()
	file, err := os.Create(destination)
	if err != nil {
		return "", fmt.Errorf("save %s: %w", path.Base(address), err)
	}
	digest := sha256.New()
	written, err := io.Copy(io.MultiWriter(file, digest), io.LimitReader(body, updateDownloadLimit+1))
	closeErr := file.Close()
	if err != nil {
		return "", fmt.Errorf("download %s: %w", path.Base(address), err)
	}
	if closeErr != nil {
		return "", fmt.Errorf("save %s: %w", path.Base(address), closeErr)
	}
	if written > updateDownloadLimit {
		return "", fmt.Errorf("%s is larger than %d MB", path.Base(address), updateDownloadLimit>>20)
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func (installer *updateInstaller) get(ctx context.Context, address string) (io.ReadCloser, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "miko-desktop")
	response, err := installer.client.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, errors.New(response.Status)
	}
	return response.Body, nil
}

func replaceExecutable(archive string, executable string) error {
	if executable == "" {
		return errors.New("can't find the running miko")
	}
	replacement := executable + replacementExtension
	if err := extractBinary(archive, replacement); err != nil {
		os.Remove(replacement)
		return err
	}
	if err := os.Rename(replacement, executable); err != nil {
		os.Remove(replacement)
		return fmt.Errorf("replace %s: %w", executable, err)
	}
	return nil
}

func extractBinary(archive string, destination string) error {
	file, err := os.Open(archive)
	if err != nil {
		return fmt.Errorf("open the update: %w", err)
	}
	defer file.Close()
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("read the update: %w", err)
	}
	defer unzipped.Close()
	entries := tar.NewReader(unzipped)
	for {
		header, err := entries.Next()
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("the update has no %s", linuxArchiveBinary)
		}
		if err != nil {
			return fmt.Errorf("read the update: %w", err)
		}
		if header.Typeflag == tar.TypeReg && path.Clean(header.Name) == linuxArchiveBinary {
			return writeExecutable(entries, destination)
		}
	}
}

func writeExecutable(content io.Reader, destination string) error {
	file, err := os.OpenFile(destination, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return fmt.Errorf("write the new miko: %w", err)
	}
	_, err = io.Copy(file, io.LimitReader(content, updateDownloadLimit))
	closeErr := file.Close()
	if err != nil {
		return fmt.Errorf("write the new miko: %w", err)
	}
	if closeErr != nil {
		return fmt.Errorf("write the new miko: %w", closeErr)
	}
	return nil
}
