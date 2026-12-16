package agent

import (
	"os"
	"strconv"
	"strings"
)

const (
	CPUsHeader       = "Miko-Agent-CPUs"
	MemoryHeader     = "Miko-Agent-Memory-MB"
	cgroupCPUFile    = "/sys/fs/cgroup/cpu.max"
	cgroupMemFile    = "/sys/fs/cgroup/memory.max"
	bytesPerMegabyte = 1 << 20
)

type Limits struct {
	CPUs     float64
	MemoryMB int
}

func ReadLimits() Limits {
	return Limits{CPUs: cpusFrom(readText(cgroupCPUFile)), MemoryMB: memoryFrom(readText(cgroupMemFile))}
}

func readText(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(content))
}

func cpusFrom(text string) float64 {
	fields := strings.Fields(text)
	if len(fields) != 2 || fields[0] == "max" {
		return 0
	}
	quota, quotaErr := strconv.ParseFloat(fields[0], 64)
	period, periodErr := strconv.ParseFloat(fields[1], 64)
	if quotaErr != nil || periodErr != nil || period <= 0 {
		return 0
	}
	return float64(int(quota/period*100+0.5)) / 100
}

func memoryFrom(text string) int {
	bytes, err := strconv.ParseInt(text, 10, 64)
	if err != nil || bytes <= 0 {
		return 0
	}
	return int(bytes / bytesPerMegabyte)
}
