package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	memPct,
	memUsedKB,
	memTotalKB float64
	memErr     error
	lastUpdate time.Time
}

type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return func() tea.Msg { return tickMsg(time.Now()) }
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}

	case tickMsg:
		m.memPct, m.memUsedKB, m.memTotalKB, m.memErr = readMemStats()
		m.lastUpdate = time.Time(msg)
		return m, tick()
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.memErr != nil {
		return tea.NewView(fmt.Sprintf("Memory error: %v\n\nq quit\n", m.memErr))
	}

	s := fmt.Sprintf(
		"System Dashboard\n\nLast update: %s ago\nMemory: %.1f%% (%.2f / %.2f GB)\n\nq quit\n",
		time.Since(m.lastUpdate).Round(time.Second),
		m.memPct,
		m.memUsedKB/1024/1024,
		m.memTotalKB/1024/1024,
	)

	return tea.NewView(s)
}

func main() {
	if _, err := tea.NewProgram(model{}).Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func readMemStats() (pct, usedKB, totalKB float64, err error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, 0, err
	}

	var total, available float64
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
		case "MemAvailable:":
			available = val
		}

		// if both values found, break
		if total > 0 && available > 0 {
			break
		}
	}
	if total == 0 {
		return 0, 0, 0, fmt.Errorf("MemTotal not found")
	}
	used := total - available
	pct = (used / total) * 100
	return pct, used, total, nil
}
