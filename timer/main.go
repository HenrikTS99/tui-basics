package main

import (
	"fmt"
	"os"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const (
	padding  = 2
	maxWidth = 50
)

var helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#626262")).Render

type tickMsg time.Time

type model struct {
	total     int
	remaining int
	progress  progress.Model
}

func initialModel() model {
	p := progress.New(progress.WithDefaultBlend(), progress.WithWidth(maxWidth))
	return model{total: 5, remaining: 5, progress: p}
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return tick()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.Mod == tea.ModCtrl && msg.Code == 'c' {
			return m, tea.Quit
		}

	case tickMsg:
		m.remaining--
		if m.remaining <= 0 {
			m.remaining = 0
			return m, tea.Quit
		}
		return m, tick()
	}
	return m, nil
}

func (m model) View() tea.View {
	elapsed := m.total - m.remaining
	pct := float64(elapsed) / float64(m.total)

	if m.remaining <= 0 {
		return tea.NewView(fmt.Sprintf("\n%s\nDone!\n\n", m.progress.ViewAs(1.0)))
	}

	return tea.NewView(fmt.Sprintf(
		"\n%s\n%ds remaining\n\nctrl+c quit\n",
		m.progress.ViewAs(pct),
		m.remaining,
	))
}

func main() {
	if _, err := tea.NewProgram(initialModel()).Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
