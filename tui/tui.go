package tui

import (
	"fmt"
	"os"

	"charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/tinkthemaker/sigil/scan"
)

// Screen represents the current TUI screen.
type Screen int

const (
	ScanScreen Screen = iota
	ReviewScreen
	RemediateScreen
	SummaryScreen
)

// Model is the TUI state.
type Model struct {
	Screen    Screen
	Path      string
	Findings  []scan.Finding
	Cursor    int
	Remediated int
	Ignored    int
	Width     int
	Height    int
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "1":
			m.Screen = ScanScreen
		case "2":
			m.Screen = ReviewScreen
		case "3":
			m.Screen = RemediateScreen
		case "4":
			m.Screen = SummaryScreen
		}

		if m.Screen == ReviewScreen {
			switch msg.String() {
			case "up", "k":
				if m.Cursor > 0 {
					m.Cursor--
				}
			case "down", "j":
				if m.Cursor < len(m.Findings)-1 {
					m.Cursor++
				}
			case "r":
				if m.Cursor < len(m.Findings) {
					m.Remediated++
					m.Findings = append(m.Findings[:m.Cursor], m.Findings[m.Cursor+1:]...)
					if m.Cursor >= len(m.Findings) && m.Cursor > 0 {
						m.Cursor--
					}
				}
			case "i":
				if m.Cursor < len(m.Findings) {
					m.Ignored++
					m.Findings = append(m.Findings[:m.Cursor], m.Findings[m.Cursor+1:]...)
					if m.Cursor >= len(m.Findings) && m.Cursor > 0 {
						m.Cursor--
					}
				}
			}
		}

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
	}

	return m, nil
}

// View implements tea.Model.
func (m Model) View() tea.View {
	switch m.Screen {
	case ScanScreen:
		return tea.NewView(m.scanView())
	case ReviewScreen:
		return tea.NewView(m.reviewView())
	case RemediateScreen:
		return tea.NewView(m.remediateView())
	case SummaryScreen:
		return tea.NewView(m.summaryView())
	}
	return tea.NewView("")
}

func (m Model) scanView() string {
	return TitleStyle.Render("◆  sigil") + "\n\n" +
		SubtitleStyle.Render("secrets scanner") + "\n\n" +
		"path: " + m.Path + "\n\n" +
		HelpStyle.Render("1 scan · 2 review · 3 remediate · 4 summary · q quit")
}

func (m Model) reviewView() string {
	var s string
	s += TitleStyle.Render("◆  sigil  ·  review") + "\n\n"

	if len(m.Findings) == 0 {
		s += "no findings to review\n"
	} else {
		for i, f := range m.Findings {
			style := lipgloss.NewStyle()
			if i == m.Cursor {
				style = SelectedStyle
			}
			severityStyle := severityStyle(f.Severity)
			line := fmt.Sprintf("%s  %s:%d  %s",
				severityStyle.Render(string(f.Severity)),
				f.File, f.Line, f.Pattern)
			s += style.Render(line) + "\n"
		}
	}

	s += "\n" + HelpStyle.Render("↑↓ navigate · r remediate · i ignore · 1-4 switch · q quit")
	return s
}

func (m Model) remediateView() string {
	return TitleStyle.Render("◆  sigil  ·  remediate") + "\n\n" +
		SubtitleStyle.Render("locket integration") + "\n\n" +
		"run: locket add \u003cname\u003e --stdin\n\n" +
		HelpStyle.Render("1-4 switch · q quit")
}

func (m Model) summaryView() string {
	total := m.Remediated + m.Ignored + len(m.Findings)
	return TitleStyle.Render("◆  sigil  ·  summary") + "\n\n" +
		fmt.Sprintf("total findings: %d\n", total) +
		fmt.Sprintf("remediated: %d\n", m.Remediated) +
		fmt.Sprintf("ignored: %d\n", m.Ignored) +
		fmt.Sprintf("remaining: %d\n", len(m.Findings)) + "\n" +
		HelpStyle.Render("1-4 switch · q quit")
}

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

// Run launches the TUI.
func Run(path string, findings []scan.Finding) {
	m := Model{
		Screen:   ScanScreen,
		Path:     path,
		Findings: findings,
	}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "tui error: %v\n", err)
		os.Exit(1)
	}
}
