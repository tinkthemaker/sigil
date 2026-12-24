package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanner_Scan(t *testing.T) {
	tmp := t.TempDir()

	// AKIAIOSFODNN7EXAMPLE is the AWS docs example key — format-valid, not real.
	content := `aws_key = "AKIAIOSFODNN7EXAMPLE"
password = "super_secret_123"
# This is a test file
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

// Forty 'A' chars — valid base64, valid AWS secret length.
const fakeAWSSecret = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func TestPattern_AWSSecret_CanonicalKey(t *testing.T) {
	scanner := NewScanner()

	cases := []struct {
		name     string
		input    string
		wantFind bool
	}{
		{
			name:     "env var with quotes",
			input:    `aws_secret_access_key = "` + fakeAWSSecret + `"`,
			wantFind: true,
		},
		{
			name:     "yaml colon no quotes",
			input:    `aws_secret_access_key: ` + fakeAWSSecret,
			wantFind: true,
		},
		{
			name:     "export statement",
			input:    "export AWS_SECRET_ACCESS_KEY=" + fakeAWSSecret,
			wantFind: true,
		},
		{
			name:     "aws_secret_key shorthand",
			input:    `aws_secret_key = "` + fakeAWSSecret + `"`,
			wantFind: true,
		},
		{
			name:     "aws_region should not match",
			input:    `aws_region = "us-east-1"`,
			wantFind: false,
		},
		{
			name:     "aws_config_file should not match",
			input:    `aws_config_file = /home/user/.aws/config`,
			wantFind: false,
		},
		{
			name:     "bare SHA1 hash near aws comment should not match",
			input:    `# aws checksum: ` + fakeAWSSecret,
			wantFind: false,
		},
		{
			name:     "aws_endpoint with 40-char base64 should not match",
			input:    `aws_endpoint = "` + fakeAWSSecret + `"`,
			wantFind: false,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tmp := t.TempDir()
			f := filepath.Join(tmp, "env.go")
			os.WriteFile(f, []byte(c.input+"\n"), 0644)

			findings, err := scanner.Scan(tmp)
			if err != nil {
				t.Fatal(err)
			}

			found := false
			for _, fnd := range findings {
				if fnd.Pattern == "AWS Secret Access Key" {
					found = true
				}
			}
			if found != c.wantFind {
				t.Errorf("AWS Secret match=%v, want %v (input: %s)", found, c.wantFind, c.input)
			}
		})
	}
}

func TestPattern_AWSSecret_ConfidenceBumped(t *testing.T) {
	for _, p := range DefaultPatterns() {
		if p.Name == "AWS Secret Access Key" {
			if p.Confidence != 85 {
				t.Errorf("AWS Secret confidence = %d, want 85", p.Confidence)
			}
			return
		}
	}
	t.Error("AWS Secret Access Key pattern not found")
}

// patternMatchSecret is a secret that reliably matches the Generic Secret
// pattern: password + value >= 8 chars of [A-Za-z0-9_!@#$%^&*-].
const patternMatchSecret = `password = "supersecretpass123"`
