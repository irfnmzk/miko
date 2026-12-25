package home

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const savedFileMode = 0o600

var ErrTooLarge = errors.New("the save is larger than the storage left")

type applying struct {
	savedFolder string
	written     map[string]int64
	total       int64
	maxBytes    int64
	progress    *copyCounter
}

func Apply(stream io.Reader, savedFolder string, previous Manifest, maxBytes int64, progress Progress) (Manifest, error) {
	compressed, err := gzip.NewReader(stream)
	if err != nil {
		return nil, fmt.Errorf("read the save: %w", err)
	}
	defer compressed.Close()
	archive := tar.NewReader(compressed)
	expected, _ := strconv.ParseInt(compressed.Comment, 10, 64)
	state := &applying{savedFolder: savedFolder, written: map[string]int64{}, maxBytes: maxBytes, progress: newCopyCounter(expected, progress)}
	var current Manifest
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read the save: %w", err)
		}
		if header.Name == ManifestName {
			if current, err = ReadManifest(archive); err != nil {
				return nil, err
			}
			continue
		}
		if err := state.applyFile(archive, header); err != nil {
			return nil, err
		}
	}
	if current == nil {
		return nil, errors.New("read the save: the list of files is missing")
	}
	removeDeleted(savedFolder, previous, current)
	state.trustedSizes(current, previous)
	return current, nil
}

func (state *applying) trustedSizes(current Manifest, previous Manifest) {
	for each, entry := range current {
		if entry.Link != "" {
			entry.Size = 0
		} else if written, found := state.written[each]; found {
			entry.Size = written
		} else if old, found := previous[each]; found {
			entry.Size = old.Size
		} else {
			entry.Size = 0
		}
		current[each] = entry
	}
}

func (state *applying) applyFile(archive *tar.Reader, header *tar.Header) error {
	if header.Typeflag != tar.TypeReg || !ValidPath(header.Name) {
		return fmt.Errorf("read the save: refused entry %q", header.Name)
	}
	target := filepath.Join(state.savedFolder, filepath.FromSlash(header.Name))
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return fmt.Errorf("save %s: %w", header.Name, err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(target), ".miko-saving-*")
	if err != nil {
		return fmt.Errorf("save %s: %w", header.Name, err)
	}
	copied, copyErr := io.Copy(io.MultiWriter(temporary, state.progress), state.limited(archive))
	closeErr := temporary.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		os.Remove(temporary.Name())
		return fmt.Errorf("save %s: %w", header.Name, err)
	}
	os.Chmod(temporary.Name(), savedFileMode)
	os.Chtimes(temporary.Name(), time.Now(), header.ModTime)
	if err := os.Rename(temporary.Name(), target); err != nil {
		os.Remove(temporary.Name())
		return fmt.Errorf("save %s: %w", header.Name, err)
	}
	state.written[header.Name] = copied
	state.total += copied
	return nil
}

func (state *applying) limited(source io.Reader) io.Reader {
	if state.maxBytes <= 0 {
		return source
	}
	return &limitReader{source: source, left: state.maxBytes - state.total}
}

type limitReader struct {
	source io.Reader
	left   int64
}

func (reader *limitReader) Read(buffer []byte) (int, error) {
	if reader.left <= 0 {
		var probe [1]byte
		if read, _ := reader.source.Read(probe[:]); read > 0 {
			return 0, ErrTooLarge
		}
		return 0, io.EOF
	}
	if int64(len(buffer)) > reader.left {
		buffer = buffer[:reader.left]
	}
	read, err := reader.source.Read(buffer)
	reader.left -= int64(read)
	return read, err
}

func removeDeleted(savedFolder string, previous Manifest, current Manifest) {
	for each := range previous {
		if _, kept := current[each]; kept {
			continue
		}
		os.Remove(filepath.Join(savedFolder, filepath.FromSlash(each)))
		pruneEmptyParents(savedFolder, each)
	}
}

func pruneEmptyParents(savedFolder string, removed string) {
	parent := filepath.Dir(filepath.FromSlash(removed))
	for parent != "." && parent != string(filepath.Separator) && !strings.HasPrefix(parent, "..") {
		if os.Remove(filepath.Join(savedFolder, parent)) != nil {
			return
		}
		parent = filepath.Dir(parent)
	}
}
