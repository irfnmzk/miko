package instance

import (
	"errors"
	"fmt"
	"path/filepath"
)

var ErrInUse = errors.New("another miko is already using this home")

type Lock struct {
	release func() error
}

func Claim(directory string) (*Lock, error) {
	path := filepath.Join(directory, "miko.lock")
	release, err := lockFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w (%s): %v", ErrInUse, directory, err)
	}
	return &Lock{release: release}, nil
}

func (lock *Lock) Release() error {
	return lock.release()
}
