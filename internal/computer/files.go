package computer

import (
	"context"
	"fmt"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
)

const writeFileScript = `mkdir -p "$(dirname "$1")" && cat > "$1"`

func (computer *Computer) ReadFile(ctx context.Context, hostPath string) ([]byte, error) {
	boxPath, err := computer.BoxPath(hostPath)
	if err != nil {
		return nil, err
	}
	if err := computer.Ensure(ctx); err != nil {
		return nil, err
	}
	content, err := computer.docker(ctx, nil, "exec", computer.options.Name, "cat", "--", boxPath)
	if err != nil {
		computer.forgetIfStopped(err)
		if strings.Contains(err.Error(), "No such file") {
			return nil, fmt.Errorf("read %s: %w", boxPath, harness.ErrFileNotFound)
		}
		return nil, fmt.Errorf("read %s: %w", boxPath, err)
	}
	return content, nil
}

func (computer *Computer) WriteFile(ctx context.Context, hostPath string, content []byte) error {
	boxPath, err := computer.BoxPath(hostPath)
	if err != nil {
		return err
	}
	if err := computer.Ensure(ctx); err != nil {
		return err
	}
	if content == nil {
		content = []byte{}
	}
	_, err = computer.docker(ctx, content, "exec", "--interactive", computer.options.Name, "bash", "-c", writeFileScript, "miko-write", boxPath)
	if err != nil {
		computer.forgetIfStopped(err)
		return fmt.Errorf("write %s: %w", boxPath, err)
	}
	return nil
}
