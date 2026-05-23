package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanner_Scan(t *testing.T) {
	tmp := t.TempDir()

	// Create a file with secrets
	content := `api_key = "AKIAIOSFODNN7EXAMPLE"
password = "super_secret_123"
// This is a test file
`
	f := filepath.Join(tmp, "config.py")
	if err := os.WriteFile(f, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	scanner := NewScanner()
	findings, err := scanner.Scan(tmp)
	if err != nil {
		t.Fatal(err)
	}

	if len(findings) == 0 {
		t.Fatal("expected findings, got none")
	}

	// Should find AWS key
	var foundAWS bool
	for _, f := range findings {
		if f.Pattern == "AWS Access Key ID" {
			foundAWS = true
			if f.Line != 1 {
				t.Errorf("expected line 1, got %d", f.Line)
			}
		}
	}
	if !foundAWS {
		t.Error("expected to find AWS Access Key ID")
	}
}

func TestScanner_SkipTestFiles(t *testing.T) {
	tmp := t.TempDir()

	// Create a test file that should be skipped
	content := `api_key = "AKIAIOSFODNN7EXAMPLE"
`
	f := filepath.Join(tmp, "config.test.py")
	if err := os.WriteFile(f, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	scanner := NewScanner()
	findings, err := scanner.Scan(tmp)
	if err != nil {
		t.Fatal(err)
	}

	if len(findings) != 0 {
		t.Errorf("expected 0 findings in test file, got %d", len(findings))
	}
}
