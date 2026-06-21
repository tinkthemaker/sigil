package report

import (
	"fmt"
	"os"
	"strings"

	"github.com/tinkthemaker/sigil/scan"
)

// WriteMarkdown writes a human-readable summary. Matches are masked.
func WriteMarkdown(path string, findings []scan.Finding, scanPath string) error {
	var b strings.Builder
	b.WriteString("# Sigil Scan Report\n\n")
	b.WriteString(fmt.Sprintf("**Path:** %s\n\n", scanPath))
	b.WriteString(fmt.Sprintf("**Findings:** %d\n\n", len(findings)))

	s := summarize(findings)
	b.WriteString("## Summary\n\n")
	b.WriteString(fmt.Sprintf("- Critical: %d\n", s.Critical))
	b.WriteString(fmt.Sprintf("- High: %d\n", s.High))
	b.WriteString(fmt.Sprintf("- Medium: %d\n", s.Medium))
	b.WriteString(fmt.Sprintf("- Low: %d\n\n", s.Low))

	if len(findings) > 0 {
		b.WriteString("## Findings\n\n")
		for _, f := range findings {
			b.WriteString(fmt.Sprintf("### %s\n\n", f.Pattern))
			b.WriteString(fmt.Sprintf("- **File:** %s\n", f.File))
			b.WriteString(fmt.Sprintf("- **Line:** %d\n", f.Line))
			b.WriteString(fmt.Sprintf("- **Column:** %d\n", f.Column))
			b.WriteString(fmt.Sprintf("- **Severity:** %s\n", f.Severity))
			b.WriteString(fmt.Sprintf("- **Match:** `%s`\n\n", f.Masked()))
		}
	}

	return os.WriteFile(path, []byte(b.String()), 0644)
}
