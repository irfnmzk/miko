package home

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const restoredRoot = "home/"

func WriteRestore(output io.Writer, savedFolder string, manifest Manifest, saveNumber int, progress Progress) error {
	compressed := gzip.NewWriter(output)
	archive := tar.NewWriter(compressed)
	counter := newCopyCounter(manifest.Bytes(), progress)
	for _, each := range manifest.sortedPaths() {
		if err := addRestored(archive, savedFolder, manifest[each], counter); err != nil {
			return err
		}
	}
	marker := []byte(strconv.Itoa(saveNumber) + "\n")
	header := &tar.Header{Typeflag: tar.TypeReg, Name: restoredRoot + MarkerFile, Size: int64(len(marker)), Mode: 0o644, ModTime: time.Now(), Format: tar.FormatPAX}
	if err := archive.WriteHeader(header); err != nil {
		return fmt.Errorf("pack the restore: %w", err)
	}
	if _, err := archive.Write(marker); err != nil {
		return fmt.Errorf("pack the restore: %w", err)
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("pack the restore: %w", err)
	}
	return compressed.Close()
}

func addRestored(archive *tar.Writer, savedFolder string, entry Entry, counter *copyCounter) error {
	header := &tar.Header{Name: restoredRoot + entry.Path, Mode: int64(entry.Mode), ModTime: time.Unix(0, entry.ModTime), Format: tar.FormatPAX}
	if entry.Link != "" {
		header.Typeflag = tar.TypeSymlink
		header.Linkname = entry.Link
		return archive.WriteHeader(header)
	}
	file, err := os.Open(filepath.Join(savedFolder, filepath.FromSlash(entry.Path)))
	if err != nil {
		return nil
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil
	}
	header.Typeflag = tar.TypeReg
	header.Size = info.Size()
	if err := archive.WriteHeader(header); err != nil {
		return fmt.Errorf("pack %s: %w", entry.Path, err)
	}
	if _, err := io.CopyN(io.MultiWriter(archive, counter), file, info.Size()); err != nil {
		return fmt.Errorf("pack %s: %w", entry.Path, err)
	}
	return nil
}
