package scan

import (
	"fmt"
	"strings"
)

// Severity levels for findings.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
)

// Finding represents a single secret discovered in a file.
type Finding struct {
	File       string   `json:"file"`
	Line       int      `json:"line"`
	Column     int      `json:"column"`
	Match      string   `json:"match"`
	Pattern    string   `json:"pattern"`
	Severity   Severity `json:"severity"`
	Confidence int      `json:"confidence"` // 0-100
}

// Masked returns the matched secret with the middle replaced by asterisks,
// safe to print to terminals, logs, and reports.
func (f Finding) Masked() string {
	m := f.Match
	if len(m) <= 8 {
		return strings.Repeat("*", len(m))
	}
	masked := len(m) - 6
	if masked > 12 {
		masked = 12
	}
	return m[:4] + strings.Repeat("*", masked) + m[len(m)-2:]
}

// String returns a human-readable summary. The secret itself is masked.
func (f Finding) String() string {
	return fmt.Sprintf("[%s] %s:%d:%d — %s (%s)",
		f.Severity, f.File, f.Line, f.Column, f.Pattern, f.Masked())
}
