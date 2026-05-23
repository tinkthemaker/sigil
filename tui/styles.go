package tui

import "charm.land/lipgloss/v2"

var (
	TitleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#00d4ff"))

	SubtitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#8ecae6"))

	HelpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#5c5c5c"))

	CriticalStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#ff6b6b"))

	HighStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#ffd93d"))

	MediumStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6bcb77"))

	LowStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#4d96ff"))

	SelectedStyle = lipgloss.NewStyle().
		Background(lipgloss.Color("#1e3a5f")).
		Foreground(lipgloss.Color("#ffffff"))
)
