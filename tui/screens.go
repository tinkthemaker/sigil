package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/tinkthemaker/sigil/scan"
)

// View implements tea.Model.
func (m Model) View() tea.View {
	var body string
	switch m.screen {
	case ScanScreen:
		body = m.scanView()
	case ReviewScreen:
		body = m.reviewView()
	case RemediateScreen:
		body = m.remediateView()
	case SummaryScreen:
		body = m.summaryView()
	}
	if m.toast != "" {
		body += "\n" + ToastStyle.Render(m.toast)
	}
	return tea.NewView(body)
}

func (m Model) header(crumb string) string {
	title := TitleStyle.Render("◆ sigil")
	if crumb != "" {
		title += DimStyle.Render(" · " + crumb)
	}
	return title + "\n"
}

// ─── scan ───────────────────────────────────────────────────────────────────

func (m Model) scanView() string {
	var b strings.Builder
	b.WriteString(m.header(""))
	b.WriteString(SubtitleStyle.Render("secrets scanner · v"+m.version) + "\n\n")

	b.WriteString(m.pathInput.View() + "\n\n")

	switch {
	case m.scanning:
		b.WriteString(spinFrames[m.frame%len(spinFrames)] + " scanning…\n")
	case m.scanErr != "":
		b.WriteString(ErrorStyle.Render("scan error: "+m.scanErr) + "\n")
	case m.scanned:
		b.WriteString(fmt.Sprintf("→ %d finding(s) in %s\n", len(m.items), m.scanDur.Round(time.Millisecond)))
	}

	b.WriteString("\n" + HelpStyle.Render("type to edit path · enter scan · tab review · ctrl+c quit"))
	return b.String()
}

// ─── review ─────────────────────────────────────────────────────────────────

func statusMark(s itemStatus) string {
	switch s {
	case statusRemediated:
		return TitleStyle.Render("◆")
	case statusIgnored:
		return DimStyle.Render("-")
	}
	return DimStyle.Render("·")
}

func (m Model) reviewView() string {
	var b strings.Builder
	b.WriteString(m.header("review"))

	sc := m.severityCounts()
	b.WriteString(SubtitleStyle.Render(fmt.Sprintf("%d findings · ", len(m.items))) +
		CriticalStyle.Render(fmt.Sprintf("%d crit", sc[scan.SeverityCritical])) + DimStyle.Render(" · ") +
		HighStyle.Render(fmt.Sprintf("%d high", sc[scan.SeverityHigh])) + DimStyle.Render(" · ") +
		MediumStyle.Render(fmt.Sprintf("%d med", sc[scan.SeverityMedium])) + DimStyle.Render(" · ") +
		LowStyle.Render(fmt.Sprintf("%d low", sc[scan.SeverityLow])) + "\n\n")

	if len(m.items) == 0 {
		b.WriteString(DimStyle.Render("no findings — clean as a whistle") + "\n")
	} else {
		visible := m.listHeight()
		end := m.offset + visible
		if end > len(m.items) {
			end = len(m.items)
		}
		if m.offset > 0 {
			b.WriteString(DimStyle.Render(fmt.Sprintf("  ↑ %d more", m.offset)) + "\n")
		}
		for i := m.offset; i < end; i++ {
			b.WriteString(m.reviewRow(i) + "\n")
		}
		if end < len(m.items) {
			b.WriteString(DimStyle.Render(fmt.Sprintf("  ↓ %d more", len(m.items)-end)) + "\n")
		}
	}

	if m.details && m.cursor < len(m.items) {
		b.WriteString("\n" + m.detailPanel(m.items[m.cursor]) + "\n")
	}

	b.WriteString("\n" + HelpStyle.Render("↑↓ move · r remediate · i ignore · d details · tab summary · esc rescan · q quit"))
	return b.String()
}

func (m Model) reviewRow(i int) string {
	it := m.items[i]
	f := it.finding
	loc := fmt.Sprintf("%s:%d", f.File, f.Line)
	if len(loc) > 32 {
		loc = "…" + loc[len(loc)-31:]
	}
	row := fmt.Sprintf("%s %s  %-32s  %-26s  %s",
		statusMark(it.status), severityTag(f.Severity), loc,
		strings.ToLower(f.Pattern), DimStyle.Render(f.Masked()))
	if it.storedAs != "" {
		row += DimStyle.Render("  → " + it.storedAs)
	}
	prefix := "  "
	if i == m.cursor {
		prefix = TitleStyle.Render("→ ")
	}
	return prefix + row
}

func (m Model) detailPanel(it item) string {
	f := it.finding
	bar := confidenceBar(f.Confidence)
	status := map[itemStatus]string{
		statusPending:    "pending",
		statusRemediated: "remediated → " + it.storedAs,
		statusIgnored:    "ignored",
	}[it.status]
	body := fmt.Sprintf(
		"pattern     %s\nseverity    %s\nlocation    %s:%d:%d\nmatch       %s\nconfidence  %s %d%%\nstatus      %s",
		strings.ToLower(f.Pattern),
		severityStyle(f.Severity).Render(string(f.Severity)),
		f.File, f.Line, f.Column,
		f.Masked(),
		bar, f.Confidence,
		status,
	)
	return PanelStyle.Render(body)
}

func confidenceBar(pct int) string {
	full := pct / 10
	if full > 10 {
		full = 10
	}
	return TitleStyle.Render(strings.Repeat("█", full)) + DimStyle.Render(strings.Repeat("░", 10-full))
}

// ─── remediate ──────────────────────────────────────────────────────────────

func (m Model) remediateView() string {
	var b strings.Builder
	b.WriteString(m.header("remediate"))

	if m.target >= len(m.items) {
		return b.String() + DimStyle.Render("nothing selected") + "\n\n" + HelpStyle.Render("esc back")
	}
	f := m.items[m.target].finding
	b.WriteString(severityTag(f.Severity) + " " + strings.ToLower(f.Pattern) + "\n")
	b.WriteString(DimStyle.Render(fmt.Sprintf("%s:%d:%d · %s", f.File, f.Line, f.Column, f.Masked())) + "\n\n")

	if m.manual != "" {
		// Locket onboarding: show install instructions before the manual command
		b.WriteString(ErrorStyle.Render("locket not found in PATH") + "\n\n")
		b.WriteString(DimStyle.Render("locket is your encrypted secrets vault.") + "\n")
		b.WriteString(DimStyle.Render("install: ") + "go install github.com/tinkthemaker/locket@latest" + "\n")
		b.WriteString(DimStyle.Render("learn:   ") + "github.com/tinkthemaker/locket" + "\n\n")

		if m.remErr != "" && m.remErr != "locket not found in PATH" {
			b.WriteString(ErrorStyle.Render(m.remErr) + "\n\n")
		}
		b.WriteString("or run this yourself, then mark as handled:\n\n")
		b.WriteString(PanelStyle.Render(m.manual) + "\n\n")
		b.WriteString(HelpStyle.Render("m mark as handled · esc back"))
		return b.String()
	}

	b.WriteString("store in locket as:\n")
	b.WriteString(m.nameInput.View() + "\n\n")

	if m.remBusy {
		b.WriteString(spinFrames[m.frame%len(spinFrames)] + " storing…\n\n")
	} else if m.remErr != "" {
		b.WriteString(ErrorStyle.Render(m.remErr) + "\n\n")
	}

	b.WriteString(HelpStyle.Render("type to edit name · enter store · esc back"))
	return b.String()
}

// ─── summary ────────────────────────────────────────────────────────────────

func (m Model) summaryView() string {
	var b strings.Builder
	b.WriteString(m.header("summary"))

	pending, remediated, ignored := m.counts()
	sc := m.severityCounts()

	left := fmt.Sprintf("found       %d\nremediated  %d\nignored     %d\npending     %d",
		len(m.items), remediated, ignored, pending)
	right := fmt.Sprintf("%s  %d\n%s      %d\n%s    %d\n%s       %d",
		CriticalStyle.Render("critical"), sc[scan.SeverityCritical],
		HighStyle.Render("high"), sc[scan.SeverityHigh],
		MediumStyle.Render("medium"), sc[scan.SeverityMedium],
		LowStyle.Render("low"), sc[scan.SeverityLow])

	panels := lipgloss.JoinHorizontal(lipgloss.Top,
		PanelStyle.Render(left), " ", PanelStyle.Render(right))
	b.WriteString(panels + "\n")

	if pending == 0 && len(m.items) > 0 {
		b.WriteString("\n" + TitleStyle.Render("◆ all findings handled") + "\n")
	}

	b.WriteString("\n" + HelpStyle.Render("j export json · m export markdown · tab review · q quit"))
	return b.String()
}
