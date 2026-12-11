package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type MemStats struct {
	TotalKB,
	AvailableKB,
	FreeKB,
	UsedKB,
	BuffersKB,
	CachedKB,
	ActiveKB,
	UsedPct float64
}

func readMemStats() (MemStats, error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return MemStats{}, err
	}

	var total, available, free, buffer, cached, active float64
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		val, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			total = val
		case "MemFree:":
			free = val
		case "MemAvailable:":
			available = val
		case "Buffers:":
			buffer = val
		case "Cached:":
			cached = val
		case "Active:":
			active = val
		}
	}
	if total == 0 {
		return MemStats{}, fmt.Errorf("MemTotal not found")
	}
	used := total - available
	return MemStats{
		TotalKB:     total,
		AvailableKB: available,
		FreeKB:      free,
		UsedKB:      used,
		BuffersKB:   buffer,
		CachedKB:    cached,
		ActiveKB:    active,
		UsedPct:     (used / total) * 100,
	}, nil
}
