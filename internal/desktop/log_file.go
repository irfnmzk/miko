package desktop

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

const logFile = "desktop.log"

func logToHome(home string) (func(), error) {
	file, err := os.OpenFile(filepath.Join(home, logFile), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open desktop log: %w", err)
	}
	log.SetOutput(io.MultiWriter(os.Stderr, file))
	return func() {
		log.SetOutput(os.Stderr)
		file.Close()
	}, nil
}
