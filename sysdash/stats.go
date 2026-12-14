package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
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

type CPUStats struct {
	UsagePct float64
	prevIdle,
	prevTotal uint64
	TempC                float64
	HasTemp              bool
	Load1, Load5, Load15 float64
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

func getCPUPct(prevTotal, prevIdle uint64) (CPUPct float64, total, idle uint64, err error) {
	file, err := os.Open("/proc/stat")
	if err != nil {
		return 0, 0, 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return 0, 0, 0, err
		}
		return 0, 0, 0, fmt.Errorf("empty /proc/stat")
	}
	first := scanner.Text()
	total, idle, err = parseCPULine(first)
	if err != nil {
		return 0, 0, 0, err
	}

	totalDelta := total - prevTotal
	idleDelta := idle - prevIdle
	if prevTotal == 0 || totalDelta <= 0 {
		return 0.0, total, idle, nil
	}
	return (1.0 - float64(idleDelta)/float64(totalDelta)) * 100, total, idle, nil
}

func parseCPULine(line string) (uint64, uint64, error) {
	var total, idle uint64
	fields := strings.Fields(line)
	if len(fields) < 6 {
		return 0, 0, fmt.Errorf("malformed /proc/stat cpu line")
	}

	for i, field := range fields[1:] {
		val, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return 0, 0, err
		}
		// get idle and iowait, (off by one due to fields[1:])
		if i == 3 || i == 4 {
			idle += val
		}
		total += val

	}
	return total, idle, nil
}

func readCPUStats(prevTotal, prevIdle uint64) (CPUStats, error) {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return CPUStats{}, err
	}
	var usagePct, tempC, load1, load5, load15 float64
	var idle, total uint64

	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return CPUStats{}, fmt.Errorf("malformed /proc/loadavg")
	}

	loads := [3]float64{}
	for i := range loads {
		v, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			return CPUStats{}, err
		}
		loads[i] = v
	}
	load1, load5, load15 = loads[0], loads[1], loads[2]

	tempC, err = findCPUTempC()
	hasTemp := err == nil
	if err != nil {
		tempC = 0
	}

	usagePct, total, idle, err = getCPUPct(prevTotal, prevIdle)
	if err != nil {
		return CPUStats{}, err
	}
	return CPUStats{
		UsagePct:  usagePct,
		prevIdle:  idle,
		prevTotal: total,
		TempC:     tempC,
		HasTemp:   hasTemp,
		Load1:     load1,
		Load5:     load5,
		Load15:    load15,
	}, nil
}

func findCPUTempC() (float64, error) {
	zones, err := filepath.Glob("/sys/class/thermal/thermal_zone*")
	if err != nil {
		return 0, err
	}

	for _, zone := range zones {
		nameBytes, err := os.ReadFile(filepath.Join(zone, "type"))
		if err != nil {
			continue
		}
		if strings.TrimSpace(string(nameBytes)) == "x86_pkg_temp" {
			tempBytes, err := os.ReadFile(filepath.Join(zone, "temp"))
			if err != nil {
				return 0, err
			}
			v, err := strconv.ParseFloat(strings.TrimSpace(string(tempBytes)), 64)
			if err != nil {
				return 0, err
			}
			return v / 1000, nil
		}
	}
	return 0, fmt.Errorf("x86_pkg_temp not found")
}
