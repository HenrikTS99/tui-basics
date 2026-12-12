package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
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

type SysStats struct {
	OS            string
	Kernel        string
	Uptime        time.Duration
	BatteryPct    int
	BatteryStatus string
}

func readSysStats() (SysStats, error) {
	var osName, prettyName, version, kernel, batteryStatus string
	var uptime time.Duration
	var batteryPct int
	// get Kernel
	data, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return SysStats{}, err
	}
	kernel = strings.TrimSpace(string(data))

	// get os
	data, err = os.ReadFile("/etc/os-release")
	if err != nil {
		return SysStats{}, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if value, ok := strings.CutPrefix(line, "PRETTY_NAME="); ok {
			prettyName = strings.Trim(value, "\"")
		}
		if value, ok := strings.CutPrefix(line, "BUILD_ID="); ok {
			version = strings.Trim(value, "\"")
		}
	}
	if version != "" {
		osName = prettyName + " " + version
	} else {
		osName = prettyName
	}

	// get uptime
	data, err = os.ReadFile("/proc/uptime")
	if err != nil {
		return SysStats{}, err
	}
	fields := strings.Fields(string(data))
	if len(fields) < 1 {
		return SysStats{}, fmt.Errorf("malformed /proc/uptime")
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return SysStats{}, err
	}
	uptime = time.Duration(seconds * float64(time.Second))

	// get battery percent
	data, err = os.ReadFile("/sys/class/power_supply/BAT0/capacity")
	if err != nil {
		return SysStats{
			OS:            osName,
			Kernel:        kernel,
			Uptime:        uptime,
			BatteryPct:    0,
			BatteryStatus: "No battery found",
		}, nil
	}
	batteryPct, err = strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return SysStats{
			OS:            osName,
			Kernel:        kernel,
			Uptime:        uptime,
			BatteryPct:    0,
			BatteryStatus: "No battery found",
		}, nil
	}

	// get battery status
	data, err = os.ReadFile("/sys/class/power_supply/BAT0/status")
	if err != nil {
		return SysStats{
			OS:            osName,
			Kernel:        kernel,
			Uptime:        uptime,
			BatteryPct:    batteryPct,
			BatteryStatus: "No status found",
		}, nil
	}
	batteryStatus = strings.TrimSpace(string(data))

	return SysStats{
		OS:            osName,
		Kernel:        kernel,
		Uptime:        uptime,
		BatteryPct:    batteryPct,
		BatteryStatus: batteryStatus,
	}, nil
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
