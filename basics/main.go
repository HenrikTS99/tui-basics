package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	choices  []string
	cursor   int
	selected map[int]struct{}
	adding   bool
	input    string
}

func initialModel() model {
	return model{
		choices: []string{"Buy carrots", "By celery", "Buy broccoli"},

		selected: make(map[int]struct{}),
	}
}

func (m model) Init() tea.Cmd {
	// Just return 'nil', which means "no I/O right now"
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	// Is key press?
	case tea.KeyPressMsg:
		// if adding new item, listen to text input
		if m.adding {
			switch msg.String() {
			case "enter":
				if m.input != "" {
					m.choices = append(m.choices, m.input)
				}
				m.input = ""
				m.adding = false

			case "esc":
				m.input = ""
				m.adding = false

			case "backspace":
				if len(m.input) > 0 {
					m.input = m.input[:len(m.input)-1]
				}
			case "space":
				m.input += " "
			default:
				if len(msg.String()) == 1 {
					m.input += msg.String()
				}
			}
			return m, nil

		}

		// Yes, what key pressed?
		switch msg.String() {

		// These keys exit program
		case "ctrl+c", "q":
			return m, tea.Quit

		// move cursor up
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.choices) - 1
			}

		// move cursor down
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}

		// add new item
		case "a":
			m.adding = true
			return m, nil

		// toggle the selected item
		case "enter", "space":
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		}
	}
	// Return the updated model to the Bulle Tea runtime
	// Not returning a command.
	return m, nil
}

func (m model) View() tea.View {
	s := "What should we buy at the market?\n\n"

	// Iterate over choices
	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		// Is this choice selected?
		checked := " " // no
		if _, ok := m.selected[i]; ok {
			checked = "x" // selected
		}

		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}

	// footer
	if m.adding {
		s += fmt.Sprintf("\nNew item: %s_\n(enter to add, esc to cancel)\n", m.input)
	} else {
		s += "\nPress a to add, q to quit.\n"
	}

	// Send the UI for rendering
	return tea.NewView(s)
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, ther's been an error: %v", err)
		os.Exit(1)
	}
}
