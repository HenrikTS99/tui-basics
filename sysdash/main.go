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

	baseStyle lipgloss.Style

	mem    MemStats
	memBar progress.Model
	memErr error

	sys    SysStats
	sysErr error

	cpu    CPUStats
	cpuBar progress.Model
	cpuErr error

	lastUpdate time.Time
}

type tickMsg time.Time

func initialModel() model {
	p := progress.New(progress.WithDefaultBlend(), progress.WithWidth(24))
	return model{
		memBar:    p,
		cpuBar:    p,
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
		m.sys, m.sysErr = readSysStats()
		m.cpu, m.cpuErr = readCPUStats(m.cpu.prevTotal, m.cpu.prevIdle)
		m.lastUpdate = time.Time(msg)
		return m, tick()
	}
	return m, nil
}

func main() {
	if _, err := tea.NewProgram(initialModel()).Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
