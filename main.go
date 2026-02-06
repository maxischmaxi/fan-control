package main

import (
	"fmt"
	"os"

	"fan-control/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if _, err := os.Stat("/sys/class/hwmon"); os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "Error: /sys/class/hwmon not found. Is this a Linux system?")
		os.Exit(1)
	}

	m := ui.New()
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
