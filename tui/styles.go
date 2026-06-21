package tui

import (
	"charm.land/lipgloss/v2"
	"github.com/tinkthemaker/sigil/scan"
)

// Fixed mid-tone palette: readable on both light and dark terminals.
var (
	colorAccent   = lipgloss.Color("#2a9d8f")
	colorSubtle   = lipgloss.Color("#7d8a99")
	colorCritical = lipgloss.Color("#c75450")
	colorHigh     = lipgloss.Color("#c79a3b")
	colorMedium   = lipgloss.Color("#4f9d69")
	colorLow      = lipgloss.Color("#4f7fc7")

	TitleStyle    = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	SubtitleStyle = lipgloss.NewStyle().Foreground(colorSubtle)
	HelpStyle     = lipgloss.NewStyle().Foreground(colorSubtle)
	DimStyle      = lipgloss.NewStyle().Foreground(colorSubtle)
	ToastStyle    = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	ErrorStyle    = lipgloss.NewStyle().Bold(true).Foreground(colorCritical)

	CriticalStyle = lipgloss.NewStyle().Bold(true).Foreground(colorCritical)
	HighStyle     = lipgloss.NewStyle().Foreground(colorHigh)
	MediumStyle   = lipgloss.NewStyle().Foreground(colorMedium)
	LowStyle      = lipgloss.NewStyle().Foreground(colorLow)

	// SelectedStyle uses reverse video so it works on any background.
	SelectedStyle = lipgloss.NewStyle().Reverse(true)

	PanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorSubtle).
			Padding(0, 1)

	InputStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorAccent).
			Padding(0, 1)
)

func severityStyle(s scan.Severity) lipgloss.Style {
	switch s {
	case scan.SeverityCritical:
		return CriticalStyle
	case scan.SeverityHigh:
		return HighStyle
	case scan.SeverityMedium:
		return MediumStyle
	case scan.SeverityLow:
		return LowStyle
	}
	return lipgloss.NewStyle()
}

// severityTag returns a fixed-width colored label like "crit" or "high".
func severityTag(s scan.Severity) string {
	tag := map[scan.Severity]string{
		scan.SeverityCritical: "crit",
		scan.SeverityHigh:     "high",
		scan.SeverityMedium:   "med ",
		scan.SeverityLow:      "low ",
	}[s]
	return severityStyle(s).Render(tag)
}
