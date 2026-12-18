package computer

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/irfnmzk/miko/internal/harness"
)

const writeFileScript = `mkdir -p "$(dirname "$1")" && cat > "$1"`

func (computer *Computer) ReadFile(ctx context.Context, hostPath string) ([]byte, error) {
	if computer.options.PC {
		return computer.readFileOnPC(ctx, hostPath)
	}
	boxPath, err := computer.BoxPath(hostPath)
	if err != nil {
		return nil, err
	}
	if err := computer.Ensure(ctx); err != nil {
		return nil, err
	}
	computer.markUsed()
	content, err := computer.inside(ctx, nil, execution{}, "cat", "--", boxPath)
	if err != nil {
		computer.forgetIfStopped(err)
		if strings.Contains(err.Error(), "No such file") {
			return nil, fmt.Errorf("read %s: %w", boxPath, harness.ErrFileNotFound)
		}
		return nil, fmt.Errorf("read %s: %w", boxPath, err)
	}
	return content, nil
}

func (computer *Computer) WriteFile(ctx context.Context, hostPath string, content io.Reader) error {
	if computer.options.PC {
		return computer.writeFileOnPC(ctx, hostPath, content)
	}
	boxPath, err := computer.BoxPath(hostPath)
	if err != nil {
		return err
	}
	if err := computer.Ensure(ctx); err != nil {
		return err
	}
	computer.markUsed()
	_, err = computer.inside(ctx, nil, execution{input: content}, "bash", "-c", writeFileScript, "miko-write", boxPath)
	if err != nil {
		computer.forgetIfStopped(err)
		return fmt.Errorf("write %s: %w", boxPath, err)
	}
	return nil
}
