package computer

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const (
	ImageRepository = "ghcr.io/irfnmzk/miko-computer"
	pullTimeout     = 30 * time.Minute
)

func Image() string {
	return ImageRepository + ":" + ImageTag
}

func (computer *Computer) ensureImage(ctx context.Context, progress Progress) error {
	if _, err := computer.docker(ctx, nil, "image", "inspect", computer.options.Image); err == nil {
		return nil
	}
	if computer.options.LocalImage {
		return offlineProblem(fmt.Sprintf("The computer image %s isn't on this machine. Build it with make computer-image.", computer.options.Image))
	}
	progress("Pulling computer image…")
	pullCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), pullTimeout)
	defer cancel()
	if _, err := computer.docker(pullCtx, nil, "pull", computer.options.Image); err != nil {
		return offlineProblem(pullProblem(computer.options.Image, err))
	}
	return nil
}

func pullProblem(image string, err error) string {
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "manifest unknown") || strings.Contains(message, "not found") {
		return fmt.Sprintf("The computer image %s isn't published yet. It is usually ready about 15 minutes after an update.", image)
	}
	return fmt.Sprintf("Couldn't pull the computer image %s: %v", image, err)
}

func (computer *Computer) PullImage(ctx context.Context) error {
	if computer.options.PC {
		return nil
	}
	if computer.options.Standalone {
		return nil
	}
	return computer.ensureImage(ctx, func(string) {})
}
