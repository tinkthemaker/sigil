package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tinkthemaker/sigil/scan"
)

func sampleFindings() []scan.Finding {
	return []scan.Finding{
		{File: "config.py", Line: 1, Column: 12, Match: "AKIAIOSFODNN7EXAMPLE",
			Pattern: "AWS Access Key ID", Severity: scan.SeverityCritical, Confidence: 95},
		{File: "app.js", Line: 8, Column: 3, Match: "password = hunter2hunter2",
			Pattern: "Generic Secret", Severity: scan.SeverityHigh, Confidence: 50},
	}
}

func TestWriteJSON_RoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	if err := WriteJSON(path, sampleFindings(), "."); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rep Report
	if err := json.Unmarshal(data, &rep); err != nil {
		t.Fatal(err)
	}

	if rep.Summary.Total != 2 || rep.Summary.Critical != 1 || rep.Summary.High != 1 {
		t.Errorf("bad summary: %+v", rep.Summary)
	}
	if len(rep.Findings) != 2 {
		t.Fatalf("expected 2 findings, got %d", len(rep.Findings))
	}
}

func TestWriteJSON_MasksSecrets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	if err := WriteJSON(path, sampleFindings(), "."); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "AKIAIOSFODNN7EXAMPLE") {
		t.Error("JSON report contains the raw secret")
	}
}

func TestWriteMarkdown(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.md")
	if err := WriteMarkdown(path, sampleFindings(), "myproject"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)

	for _, want := range []string{"# Sigil Scan Report", "myproject", "AWS Access Key ID", "Critical: 1", "High: 1"} {
		if !strings.Contains(got, want) {
			t.Errorf("markdown missing %q", want)
		}
	}
	if strings.Contains(got, "AKIAIOSFODNN7EXAMPLE") {
		t.Error("markdown report contains the raw secret")
	}
}

func TestSummarize_Empty(t *testing.T) {
	s := summarize(nil)
	if s.Total != 0 || s.Critical != 0 {
		t.Errorf("expected zero summary, got %+v", s)
	}
}
