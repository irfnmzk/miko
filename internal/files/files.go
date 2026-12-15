package files

import (
	"errors"
	"io/fs"
	"os"
)

var ErrIsDirectory = errors.New("path is a folder")

func Open(root string, relative string) (*os.File, fs.FileInfo, error) {
	target, err := resolve(root, relative)
	if err != nil {
		return nil, nil, err
	}
	file, err := os.Open(target)
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	if info.IsDir() {
		file.Close()
		return nil, nil, ErrIsDirectory
	}
	return file, info, nil
}
