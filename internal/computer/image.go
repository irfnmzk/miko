package computer

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"time"
)

const buildTimeout = 20 * time.Minute

//go:embed Dockerfile
var dockerfile []byte

func BuiltInImage() string {
	digest := sha256.Sum256(dockerfile)
	return "miko-computer:" + hex.EncodeToString(digest[:6])
}

func (computer *Computer) ensureImage(ctx context.Context) error {
	if _, err := computer.docker(ctx, nil, "image", "inspect", computer.options.Image); err == nil {
		return nil
	}
	buildCtx, cancel := context.WithTimeout(ctx, buildTimeout)
	defer cancel()
	if _, err := computer.docker(buildCtx, dockerfile, "build", "--tag", computer.options.Image, "-"); err != nil {
		return fmt.Errorf("build computer image %s: %w", computer.options.Image, err)
	}
	return nil
}
