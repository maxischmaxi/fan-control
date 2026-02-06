package ui

import (
	"fmt"
	"strings"

	"fan-control/internal/hwmon"
)

const barWidth = 10

func renderBar(ratio float64) string {
	filled := int(ratio * barWidth)
	if filled > barWidth {
		filled = barWidth
	}
	if filled < 0 {
		filled = 0
	}
	empty := barWidth - filled
	return barFilled.Render(strings.Repeat("█", filled)) +
		barEmpty.Render(strings.Repeat("░", empty))
}

func renderDashboard(m Model) string {
	var b strings.Builder

	// Title bar
	title := titleStyle.Render(" Fan Monitor")
	clock := timeStyle.Render(m.lastUpdate.Format("15:04:05"))
	pad := ""
	if m.width > 0 {
		gap := m.width - len(" Fan Monitor") - len(m.lastUpdate.Format("15:04:05")) - 1
		if gap > 0 {
			pad = strings.Repeat(" ", gap)
		}
	} else {
		pad = strings.Repeat(" ", 40)
	}
	b.WriteString(title + pad + clock + "\n")

	if m.err != nil {
		b.WriteString(fmt.Sprintf("\n  Error: %v\n", m.err))
	}

	// Build PWM lookup per device path
	type pwmKey struct {
		path string
		num  int
	}
	pwmMap := make(map[pwmKey]hwmon.PWM)
	for _, dev := range m.devices {
		for _, p := range dev.PWMs {
			pwmMap[pwmKey{dev.Path, p.Number}] = p
		}
	}

	// Fans section
	hasFans := false
	for _, dev := range m.devices {
		if len(dev.Fans) > 0 {
			hasFans = true
			break
		}
	}
	if hasFans {
		b.WriteString(sectionStyle.Render(" FANS") + "\n")
		sep := separatorStyle.Render(" " + strings.Repeat("─", 55))
		b.WriteString(sep + "\n")

		for _, dev := range m.devices {
			if len(dev.Fans) == 0 {
				continue
			}
			b.WriteString(" " + deviceStyle.Render(dev.Name) + "\n")
			for _, fan := range dev.Fans {
				label := fan.Label
				if label == "" {
					label = fmt.Sprintf("Fan %d", fan.Number)
				}

				rpm := rpmColor(fan.RPM).Render(fmt.Sprintf("%4d RPM", fan.RPM))
				ratio := float64(fan.RPM) / 2000.0
				bar := renderBar(ratio)

				// Try to find matching PWM
				pwmStr := ""
				if p, ok := pwmMap[pwmKey{dev.Path, fan.Number}]; ok {
					pwmStr = "  " + pwmColor(p.Percent).Render(fmt.Sprintf("pwm%d %d%%", p.Number, p.Percent))
				}

				line := fmt.Sprintf("   #%-4d %-18s %s  %s%s",
					fan.Number, label, rpm, bar, pwmStr)
				b.WriteString(line + "\n")
			}
		}
	}

	// Temperatures section
	hasTemps := false
	for _, dev := range m.devices {
		if len(dev.Temps) > 0 {
			hasTemps = true
			break
		}
	}
	if hasTemps {
		b.WriteString(sectionStyle.Render(" TEMPERATURES") + "\n")
		sep := separatorStyle.Render(" " + strings.Repeat("─", 55))
		b.WriteString(sep + "\n")

		for _, dev := range m.devices {
			if len(dev.Temps) == 0 {
				continue
			}
			b.WriteString(" " + deviceStyle.Render(dev.Name) + "\n")
			for _, temp := range dev.Temps {
				label := temp.Label
				if label == "" {
					label = fmt.Sprintf("Temp %d", temp.Number)
				}

				val := tempColor(temp.Celsius).Render(fmt.Sprintf("%5.1f°C", temp.Celsius))
				ratio := temp.Celsius / 100.0
				bar := renderBar(ratio)

				line := fmt.Sprintf("   %-22s %s  %s", label, val, bar)
				b.WriteString(line + "\n")
			}
		}
	}

	// PWM section (standalone, only if there are unmatched PWMs)
	hasPWMOnly := false
	for _, dev := range m.devices {
		if len(dev.PWMs) > 0 && len(dev.Fans) == 0 {
			hasPWMOnly = true
			break
		}
	}
	if hasPWMOnly {
		b.WriteString(sectionStyle.Render(" PWM") + "\n")
		sep := separatorStyle.Render(" " + strings.Repeat("─", 55))
		b.WriteString(sep + "\n")

		for _, dev := range m.devices {
			if len(dev.PWMs) == 0 || len(dev.Fans) > 0 {
				continue
			}
			b.WriteString(" " + deviceStyle.Render(dev.Name) + "\n")
			for _, p := range dev.PWMs {
				val := pwmColor(p.Percent).Render(fmt.Sprintf("%3d%%", p.Percent))
				bar := renderBar(float64(p.Percent) / 100.0)
				line := fmt.Sprintf("   pwm%-3d %s  %s", p.Number, val, bar)
				b.WriteString(line + "\n")
			}
		}
	}

	// Help line
	b.WriteString(helpStyle.Render(" q quit · r refresh · Auto-refresh 1s") + "\n")

	return b.String()
}
