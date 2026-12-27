//go:build !windows

package app

import (
	"os"
	"strconv"
	"strings"
)

// procMeminfoBytes reads one kB-valued field such as MemAvailable or MemTotal
// from /proc/meminfo. It returns 0 on platforms without that file.
func procMeminfoBytes(key string) uint64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		rest, ok := strings.CutPrefix(line, key+":")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		kb, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return 0
		}
		return kb * 1024
	}
	return 0
}

// availableMemoryBytes reads MemAvailable from /proc/meminfo on Linux. Other
// platforms without it return 0, which skips the available-memory preflight.
func availableMemoryBytes() uint64 { return procMeminfoBytes("MemAvailable") }

// totalMemoryBytes reads MemTotal from /proc/meminfo on Linux. Other platforms
// without it return 0, which skips the hard system-memory limit.
func totalMemoryBytes() uint64 { return procMeminfoBytes("MemTotal") }
