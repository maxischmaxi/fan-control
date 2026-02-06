package ui

import (
	"time"

	"fan-control/internal/hwmon"

	tea "github.com/charmbracelet/bubbletea"
)

type tickMsg time.Time

// Model holds the TUI application state.
type Model struct {
	devices    []hwmon.Device
	lastUpdate time.Time
	width      int
	height     int
	err        error
}

// New creates a new Model with an initial scan.
func New() Model {
	devices, err := hwmon.Scan()
	return Model{
		devices:    devices,
		lastUpdate: time.Now(),
		err:        err,
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Init() tea.Cmd {
	return tickCmd()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			m.devices, m.err = hwmon.Scan()
			m.lastUpdate = time.Now()
			return m, nil
		}

	case tickMsg:
		m.devices, m.err = hwmon.Scan()
		m.lastUpdate = time.Now()
		return m, tickCmd()

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

func (m Model) View() string {
	return renderDashboard(m)
}
