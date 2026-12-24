package main

import (
	"fmt"

	"github.com/tinkthemaker/sigil/scan"
)

// ANSI color codes for CLI output. Only rendered when colorEnabled() is true.
const (
	ansiReset  = "\033[0m"
	ansiRed    = "\033[31m"
	ansiYellow = "\033[33m"
	ansiGreen  = "\033[32m"
	ansiBlue   = "\033[34m"
	ansiCyan   = "\033[36m"
	ansiGray   = "\033[90m"
)

// paint wraps s in an ANSI color if color is enabled.
func paint(color, s string) string {
	if !colorEnabled() {
		return s
	}
	return color + s + ansiReset
}

func accent(s string) string { return paint(ansiCyan, s) }
func dim(s string) string    { return paint(ansiGray, s) }

func severityColor(sev scan.Severity) string {
	switch sev {
	case scan.SeverityCritical:
		return ansiRed
	case scan.SeverityHigh:
		return ansiYellow
	case scan.SeverityMedium:
		return ansiGreen
	case scan.SeverityLow:
		return ansiBlue
	}
	return ansiReset
}

// severityCount formats a severity label + count with color.
func severityCount(sev scan.Severity, n int) string {
	label := map[scan.Severity]string{
		scan.SeverityCritical: "critical",
		scan.SeverityHigh:     "high",
		scan.SeverityMedium:   "medium",
		scan.SeverityLow:      "low",
	}[sev]
	s := fmt.Sprintf("%d %s", n, label)
	return paint(severityColor(sev), s)
}
