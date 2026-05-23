package scan

import "fmt"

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

// String returns a human-readable summary.
func (f Finding) String() string {
	return fmt.Sprintf("[%s] %s:%d:%d — %s (%s)",
		f.Severity, f.File, f.Line, f.Column, f.Pattern, f.Match)
}
