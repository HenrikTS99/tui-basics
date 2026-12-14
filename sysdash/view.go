package main

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
	// sets width of the column to the width of the terminal (m.width)
	column := m.baseStyle.Width(m.width).Padding(1, 0, 0, 0).Render

	content := m.baseStyle.
		Width(m.width).
		Height(m.height).
		Render(
			lipgloss.JoinVertical(lipgloss.Left,
				column(m.headerView()),
				column(m.statsView()),
			),
		)
	return tea.NewView(content)
}

func (m model) headerView() string {
	return fmt.Sprintf("System Dashboard\nLast update: %s ago",
		time.Since(m.lastUpdate).Round(time.Second))
}

func (m model) statsView() string {
	return lipgloss.JoinHorizontal(lipgloss.Top,
		m.memoryView(),
		m.cpuView(),
		m.systemView(),
	)
}

func (m model) memoryView() string {
	if m.memErr != nil {
		return fmt.Sprintf("Memory error: %v\n\nq quit\n", m.memErr)
	}

	block := m.baseStyle.
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("221")).
		Padding(0, 1).
		Width(32).
		Height(8)

	title := m.baseStyle.Bold(true).Render

	body := lipgloss.JoinVertical(lipgloss.Left,
		title("MEM"),
		m.memBar.ViewAs(m.mem.UsedPct/100),
		fmt.Sprintf("Used:  %.2f / %.2f GB", m.mem.UsedKB/1024/1024, m.mem.TotalKB/1024/1024),
		fmt.Sprintf("Available: %.2f GB", m.mem.AvailableKB/1024/1024),
		fmt.Sprintf("Free: %.2f GB", m.mem.FreeKB/1024/1024),
		fmt.Sprintf("Cache: %.2f GB", (m.mem.CachedKB+m.mem.BuffersKB)/1024/1024),
	)
	return block.Render(body)
}

func (m model) cpuView() string {
	if m.cpuErr != nil {
		return fmt.Sprintf("CPU error: %v\n\nq quit\n", m.cpuErr)
	}

	block := m.baseStyle.
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("186")).
		Padding(0, 1).
		Width(32).
		Height(8)

	title := m.baseStyle.Bold(true).Render

	temp := "Temp: N/A"
	if m.cpu.HasTemp {
		temp = fmt.Sprintf("%.0f°C", m.cpu.TempC)
	}

	body := lipgloss.JoinVertical(lipgloss.Left,
		title("CPU"),
		m.cpuBar.ViewAs(m.cpu.UsagePct/100),
		temp,
		fmt.Sprintf("Load avg: %.2f %.2f %.2f", m.cpu.Load1, m.cpu.Load5, m.cpu.Load15),
	)
	return block.Render(body)
}

func (m model) systemView() string {
	if m.sysErr != nil {
		return fmt.Sprintf("System error: %v\n\nq quit\n", m.sysErr)
	}
	block := m.baseStyle.
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("201")).
		Padding(0, 1).
		Width(32).
		Height(8)

	title := m.baseStyle.Bold(true).Render

	battery := "Battery: N/A"
	if m.sys.BatteryStatus != "No battery found" {
		battery = fmt.Sprintf("Battery: %d%% (%s)", m.sys.BatteryPct, m.sys.BatteryStatus)
	}

	body := lipgloss.JoinVertical(lipgloss.Left,
		title("SYS"),
		fmt.Sprintf("OS: %s", m.sys.OS),
		fmt.Sprintf("Kernel: %s", m.sys.Kernel),
		fmt.Sprintf("Uptime: %s", m.sys.Uptime.Round(time.Second)),
		battery,
	)
	return block.Render(body)
}
