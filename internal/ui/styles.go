package ui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15"))

	timeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))

	sectionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("12")).
			MarginTop(1)

	separatorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))

	deviceStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("14")).
			Bold(true)

	labelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")).
			MarginTop(1)

	barFilled = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	barEmpty  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

// tempColor returns a color based on temperature thresholds.
func tempColor(celsius float64) lipgloss.Style {
	switch {
	case celsius >= 70:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("9")) // red
	case celsius >= 50:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("11")) // yellow
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("10")) // green
	}
}

// rpmColor returns a color based on RPM thresholds.
func rpmColor(rpm int) lipgloss.Style {
	switch {
	case rpm == 0:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("243")) // gray
	case rpm < 800:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("14")) // cyan
	case rpm < 1500:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("10")) // green
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("11")) // yellow
	}
}

// pwmColor returns a color for PWM percentage.
func pwmColor(percent int) lipgloss.Style {
	switch {
	case percent == 0:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
	case percent < 50:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	case percent < 80:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	}
}
