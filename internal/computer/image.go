package computer

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"time"
)

const buildTimeout = 20 * time.Minute

//go:embed image
var imageFiles embed.FS

type imageFile struct {
	name    string
	content []byte
}

func BuiltInImage() string {
	digest := sha256.New()
	for _, file := range readImageFiles() {
		digest.Write([]byte(file.name))
		digest.Write([]byte{0})
		digest.Write(file.content)
		digest.Write([]byte{0})
	}
	return "miko-computer:" + hex.EncodeToString(digest.Sum(nil)[:6])
}

func readImageFiles() []imageFile {
	entries, err := fs.ReadDir(imageFiles, "image")
	if err != nil {
		panic(fmt.Sprintf("read embedded image files: %v", err))
	}
	files := make([]imageFile, 0, len(entries))
	for _, entry := range entries {
		content, err := imageFiles.ReadFile(path.Join("image", entry.Name()))
		if err != nil {
			panic(fmt.Sprintf("read embedded %s: %v", entry.Name(), err))
		}
		files = append(files, imageFile{name: entry.Name(), content: content})
	}
	sort.Slice(files, func(left, right int) bool { return files[left].name < files[right].name })
	return files
}

func buildContext() ([]byte, error) {
	var archive bytes.Buffer
	writer := tar.NewWriter(&archive)
	for _, file := range readImageFiles() {
		header := &tar.Header{Name: file.name, Mode: 0o755, Size: int64(len(file.content)), ModTime: time.Unix(0, 0)}
		if err := writer.WriteHeader(header); err != nil {
			return nil, fmt.Errorf("pack %s: %w", file.name, err)
		}
		if _, err := writer.Write(file.content); err != nil {
			return nil, fmt.Errorf("pack %s: %w", file.name, err)
		}
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("pack image context: %w", err)
	}
	return archive.Bytes(), nil
}

func (computer *Computer) ensureImage(ctx context.Context) error {
	if _, err := computer.docker(ctx, nil, "image", "inspect", computer.options.Image); err == nil {
		return nil
	}
	archive, err := buildContext()
	if err != nil {
		return err
	}
	buildCtx, cancel := context.WithTimeout(ctx, buildTimeout)
	defer cancel()
	if _, err := computer.docker(buildCtx, bytes.NewReader(archive), "build", "--tag", computer.options.Image, "-"); err != nil {
		return fmt.Errorf("build computer image %s: %w", computer.options.Image, err)
	}
	return nil
}
