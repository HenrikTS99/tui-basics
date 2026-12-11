package main

import (
	"fmt"
	"os"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type model struct {
	mem        MemStats
	memErr     error
	lastUpdate time.Time
	memBar     progress.Model
}

type tickMsg time.Time

func initialModel() model {
	p := progress.New(progress.WithDefaultBlend(), progress.WithWidth(30))
	return model{memBar: p}
}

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
		m.mem, m.memErr = readMemStats()
		m.lastUpdate = time.Time(msg)
		return m, tick()
	}
	return m, nil
}

func (m model) View() tea.View {
	s := lipgloss.JoinVertical(lipgloss.Left,
		m.headerView(),
		"",
		m.memoryView(),
		"",
		"q quit",
	)
	return tea.NewView(s + "\n")
}

func (m model) headerView() string {
	return fmt.Sprintf("System Dashboard\nLast update: %s ago",
		time.Since(m.lastUpdate).Round(time.Second))
}

func (m model) memoryView() string {
	if m.memErr != nil {
		return fmt.Sprintf("Memory error: %v\n\nq quit\n", m.memErr)
	}
	return fmt.Sprintf(
		"Memory\n%s %.1f%%\nUsed: %.2f / %.2f GB\nAvailable: %.2f GB\nFree: %.2f GB\nBuffers: %.2f GB\nCached: %.2f GB\nActive: %.2f GB",
		m.memBar.ViewAs(m.mem.UsedPct/100),
		m.mem.UsedPct,
		m.mem.UsedKB/1024/1024, m.mem.TotalKB/1024/1024,
		m.mem.AvailableKB/1024/1024,
		m.mem.FreeKB/1024/1024,
		m.mem.BuffersKB/1024/1024,
		m.mem.CachedKB/1024/1024,
		m.mem.ActiveKB/1024/1024,
	)
}

func main() {
	if _, err := tea.NewProgram(initialModel()).Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
