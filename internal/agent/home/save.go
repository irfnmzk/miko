package home

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func Save(root string, previousList io.Reader, output io.Writer) error {
	previous, err := ReadManifest(previousList)
	if err != nil {
		return err
	}
	current, err := Scan(root)
	if err != nil {
		return fmt.Errorf("scan the home: %w", err)
	}
	compressed := gzip.NewWriter(output)
	compressed.Comment = strconv.FormatInt(bytesToSend(current, previous), 10)
	archive := tar.NewWriter(compressed)
	for _, each := range current.sortedPaths() {
		entry := current[each]
		if !mustSend(entry, previous) {
			continue
		}
		kept, err := addFile(archive, root, entry)
		if err != nil {
			return err
		}
		current[each] = kept
	}
	dropVanished(current)
	if err := addManifest(archive, current); err != nil {
		return err
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("finish the save: %w", err)
	}
	return compressed.Close()
}

func mustSend(entry Entry, previous Manifest) bool {
	old, found := previous[entry.Path]
	return entry.Link == "" && !(found && old.sameAs(entry))
}

func bytesToSend(current Manifest, previous Manifest) int64 {
	var total int64
	for _, entry := range current {
		if mustSend(entry, previous) {
			total += entry.Size
		}
	}
	return total
}

const vanished = -1

func addFile(archive *tar.Writer, root string, entry Entry) (Entry, error) {
	file, err := os.Open(filepath.Join(root, filepath.FromSlash(entry.Path)))
	if errors.Is(err, fs.ErrNotExist) {
		entry.Size = vanished
		return entry, nil
	}
	if err != nil {
		entry.ModTime = 0
		return entry, nil
	}
	defer file.Close()
	header := &tar.Header{
		Typeflag: tar.TypeReg,
		Name:     entry.Path,
		Size:     entry.Size,
		Mode:     int64(entry.Mode),
		ModTime:  time.Unix(0, entry.ModTime),
		Format:   tar.FormatPAX,
	}
	if err := archive.WriteHeader(header); err != nil {
		return entry, fmt.Errorf("save %s: %w", entry.Path, err)
	}
	copied, err := io.Copy(archive, io.LimitReader(file, entry.Size))
	if err != nil {
		return entry, fmt.Errorf("save %s: %w", entry.Path, err)
	}
	if copied < entry.Size {
		if _, err := archive.Write(make([]byte, entry.Size-copied)); err != nil {
			return entry, fmt.Errorf("save %s: %w", entry.Path, err)
		}
		entry.ModTime = 0
	}
	return entry, nil
}

func dropVanished(manifest Manifest) {
	for each, entry := range manifest {
		if entry.Size == vanished {
			delete(manifest, each)
		}
	}
}

func addManifest(archive *tar.Writer, manifest Manifest) error {
	var list bytes.Buffer
	if err := WriteManifest(&list, manifest); err != nil {
		return err
	}
	header := &tar.Header{Typeflag: tar.TypeReg, Name: ManifestName, Size: int64(list.Len()), Mode: 0o600, Format: tar.FormatPAX}
	if err := archive.WriteHeader(header); err != nil {
		return fmt.Errorf("save the list: %w", err)
	}
	_, err := archive.Write(list.Bytes())
	return err
}
