package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

const url = "https://charm.sh/"

type model struct {
	status  int
	err     error
	spinner spinner.Model
}

func initialModel() model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	return model{spinner: s}
}

func checkServer() tea.Msg {
	// Create HTTP client and make a GET request.
	c := &http.Client{Timeout: 10 * time.Second}
	res, err := c.Get(url)
	if err != nil {
		// error making request. Wrap error we recieved in a message and return it
		return errMsg{err}
	}

	// delay to visualize spinner
	time.Sleep(time.Second)

	// Recieved response from server, return HTTP status code as message
	return statusMsg(res.StatusCode)
}

type statusMsg int

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

func (m model) Init() tea.Cmd {
	// Bubbletea runtime will call when time is right
	// Start spinner and HTTP check at the same time
	return tea.Batch(m.spinner.Tick, checkServer)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case statusMsg:
		// the server returned a status message, save to model.
		// Tell bubbletea runtime we want to exit, will still render a final view with status message
		m.status = int(msg)
		return m, tea.Quit

	case errMsg:
		m.err = msg.err
		return m, tea.Quit

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case tea.KeyPressMsg:
		if msg.Mod == tea.ModCtrl && msg.Code == 'c' {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.err != nil {
		return tea.NewView(fmt.Sprintf("\nWe had some trouble: %v\n\n", m.err))
	}

	var s string
	// tell user we're doing something

	// when server responds with status, add to the current line.
	if m.status > 0 {
		s = fmt.Sprintf("%d %s!", m.status, http.StatusText(m.status))
	} else {
		s = fmt.Sprintf("%s Checking %s ... ", m.spinner.View(), url)
	}

	// send off what we came up with for rendering
	return tea.NewView("\n" + s + "\n\n")
}

func main() {
	if _, err := tea.NewProgram(initialModel()).Run(); err != nil {
		fmt.Printf("Uh oh, there was an error: %v\n", err)
		os.Exit(1)
	}
}
