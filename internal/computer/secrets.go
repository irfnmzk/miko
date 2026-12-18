package computer

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"path"
	"time"
)

const (
	secretFilesRoot = "/dev/shm/miko-secrets"
	fillLoginLimit  = 2 * time.Minute
)

type SecretFile struct {
	Name    string
	Content []byte
}

func SecretFilesFolder(botID string) string {
	return path.Join(secretFilesRoot, botID)
}

func SecretFilePath(botID string, name string) string {
	return path.Join(SecretFilesFolder(botID), name)
}

func (computer *Computer) WriteSecretFiles(ctx context.Context, botID string, files []SecretFile) error {
	if computer.options.PC {
		return ErrNotOnPC
	}
	archive, err := secretArchive(files)
	if err != nil {
		return err
	}
	folder := SecretFilesFolder(botID)
	script := `umask 077 && rm -rf "$1" && mkdir -p "$1" && tar -x -C "$1"`
	if _, err := computer.inside(ctx, nil, execution{input: bytes.NewReader(archive)}, "sh", "-c", script, "miko-secrets", folder); err != nil {
		return fmt.Errorf("write secret files: %w", err)
	}
	return nil
}

func (computer *Computer) ClearSecretFiles(ctx context.Context, botID string) error {
	if computer.options.PC {
		return nil
	}
	if _, err := computer.inside(ctx, nil, execution{}, "rm", "-rf", SecretFilesFolder(botID)); err != nil {
		return fmt.Errorf("clear secret files: %w", err)
	}
	return nil
}

func secretArchive(files []SecretFile) ([]byte, error) {
	var archive bytes.Buffer
	writer := tar.NewWriter(&archive)
	for _, file := range files {
		header := &tar.Header{Name: file.Name, Mode: 0o600, Size: int64(len(file.Content)), ModTime: time.Unix(0, 0)}
		if err := writer.WriteHeader(header); err != nil {
			return nil, fmt.Errorf("pack secret file %s: %w", file.Name, err)
		}
		if _, err := writer.Write(file.Content); err != nil {
			return nil, fmt.Errorf("pack secret file %s: %w", file.Name, err)
		}
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("pack secret files: %w", err)
	}
	return archive.Bytes(), nil
}

func (computer *Computer) FillLogin(ctx context.Context, botID string, request []byte) (string, error) {
	if computer.options.PC {
		return "", ErrNotOnPC
	}
	ctx, cancel := context.WithTimeout(ctx, fillLoginLimit)
	defer cancel()
	output, err := computer.inside(ctx, nil, execution{input: bytes.NewReader(request)}, "miko-computer-agent", "fill-login", botID)
	if err != nil {
		computer.forgetIfStopped(err)
		return "", fmt.Errorf("fill the login: %w", err)
	}
	return string(bytes.TrimSpace(output)), nil
}
