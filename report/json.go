package report

import (
	"encoding/json"
	"io"
	"os"
	"time"

	"github.com/tinkthemaker/sigil/scan"
)

// Report is the top-level JSON report.
type Report struct {
	GeneratedAt time.Time      `json:"generated_at"`
	Path        string         `json:"path"`
	Findings    []scan.Finding `json:"findings"`
	Summary     Summary        `json:"summary"`
}

// Summary holds aggregated counts.
type Summary struct {
	Total    int `json:"total"`
	Critical int `json:"critical"`
	High     int `json:"high"`
	Medium   int `json:"medium"`
	Low      int `json:"low"`
}

// WriteJSONWriter writes a JSON report to any writer. Matches are masked.
func WriteJSONWriter(w io.Writer, findings []scan.Finding, scanPath string) error {
	rep := Report{
		GeneratedAt: time.Now(),
		Path:        scanPath,
		Findings:    maskAll(findings),
		Summary:     summarize(findings),
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

// WriteJSON writes a report to a file. Matches are masked so the report
// itself never becomes a secrets leak.
func WriteJSON(path string, findings []scan.Finding, scanPath string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return WriteJSONWriter(f, findings, scanPath)
}

// maskAll copies findings with matches masked for safe persistence.
func maskAll(findings []scan.Finding) []scan.Finding {
	out := make([]scan.Finding, len(findings))
	for i, f := range findings {
		f.Match = f.Masked()
		out[i] = f
	}
	return out
}

func summarize(findings []scan.Finding) Summary {
	var s Summary
	s.Total = len(findings)
	for _, f := range findings {
		switch f.Severity {
		case scan.SeverityCritical:
			s.Critical++
		case scan.SeverityHigh:
			s.High++
		case scan.SeverityMedium:
			s.Medium++
		case scan.SeverityLow:
			s.Low++
		}
	}
	return s
}
