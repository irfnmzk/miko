package computer

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Host struct {
	computer *Computer
}

type Capacity struct {
	CPUs     float64
	MemoryMB int
}

func NewHost(ssh *SSHTarget, command string, arguments ...string) *Host {
	return &Host{computer: New(Options{SSH: ssh, Command: command, CommandArguments: arguments})}
}

func (host *Host) Close() {
	host.computer.Close()
}

func (host *Host) Check(ctx context.Context) error {
	return host.computer.Check(ctx)
}

func (host *Host) Capacity(ctx context.Context) (Capacity, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	format := "{{.NCPU}} {{.MemTotal}}"
	if host.computer.runtimeName() == "Podman" {
		format = "{{.Host.CPUs}} {{.Host.MemTotal}}"
	}
	output, err := host.computer.docker(ctx, nil, "info", "--format", format)
	if err != nil {
		return Capacity{}, err
	}
	return parseCapacity(string(output))
}

func parseCapacity(output string) (Capacity, error) {
	fields := strings.Fields(output)
	if len(fields) != 2 {
		return Capacity{}, fmt.Errorf("unexpected capacity answer %q", output)
	}
	cpus, cpuErr := strconv.ParseFloat(fields[0], 64)
	memory, memoryErr := strconv.ParseInt(fields[1], 10, 64)
	if cpuErr != nil || memoryErr != nil {
		return Capacity{}, fmt.Errorf("unexpected capacity answer %q", output)
	}
	return Capacity{CPUs: cpus, MemoryMB: int(memory / (1 << 20))}, nil
}

func (host *Host) RemoveUnusedImages(ctx context.Context, keep string) (int, error) {
	output, err := host.computer.docker(ctx, nil, "image", "ls", ImageRepository, "--format", "{{.Repository}}:{{.Tag}}")
	if err != nil {
		return 0, fmt.Errorf("list computer images: %w", err)
	}
	removed := 0
	for _, image := range strings.Fields(string(output)) {
		if image == keep {
			continue
		}
		if _, err := host.computer.docker(ctx, nil, "image", "rm", image); err == nil {
			removed++
		}
	}
	return removed, nil
}
