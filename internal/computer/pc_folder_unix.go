//go:build !windows

package computer

import "os"

func PCBaseFolder() (string, error) {
	return os.UserHomeDir()
}
