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
	width  int
	height int

	baseStyle  lipgloss.Style
	mem        MemStats
	memErr     error
	lastUpdate time.Time
	memBar     progress.Model
}

type tickMsg time.Time

func initialModel() model {
	p := progress.New(progress.WithDefaultBlend(), progress.WithWidth(24))
	return model{
		memBar:    p,
		baseStyle: lipgloss.NewStyle(),
	}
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

	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}

	// update stats every tick
	case tickMsg:
		m.mem, m.memErr = readMemStats()
		m.lastUpdate = time.Time(msg)
		return m, tick()
	}
	return m, nil
}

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
		m.systemView(),
	)
}

func (m model) systemView() string {
	return "TODO"
}

func (m model) memoryView() string {
	if m.memErr != nil {
		return fmt.Sprintf("Memory error: %v\n\nq quit\n", m.memErr)
	}

	block := m.baseStyle.
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("221")).
		Padding(0, 1).
		Width(32)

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

func main() {
	if _, err := tea.NewProgram(initialModel()).Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
