package locket

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestIsAvailable_MissingBinary(t *testing.T) {
	c := &Client{Binary: "definitely-not-a-real-binary-xyz"}
	if c.IsAvailable() {
		t.Error("expected IsAvailable to be false for missing binary")
	}
}

func TestManualCommand_QuotesSecret(t *testing.T) {
	c := NewClient()
	cmd := c.ManualCommand("MY_KEY", "plain-value")
	want := "printf %s 'plain-value' | locket add 'MY_KEY' --stdin"
	if cmd != want {
		t.Errorf("got %q, want %q", cmd, want)
	}
}

func TestManualCommand_EscapesSingleQuotes(t *testing.T) {
	c := NewClient()
	cmd := c.ManualCommand("K", "it's;rm -rf /")
	if strings.Contains(cmd, "it's;") {
		t.Errorf("single quote not escaped: %q", cmd)
	}
	if !strings.Contains(cmd, `'it'\''s;rm -rf /'`) {
		t.Errorf("expected POSIX-escaped value, got %q", cmd)
	}
}

// TestAdd_FakeBinary runs Add against a stub locket script that records
// its arguments and stdin.
func TestAdd_FakeBinary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell stub requires POSIX sh")
	}
	dir := t.TempDir()
	outFile := filepath.Join(dir, "out")
	script := "#!/bin/sh\necho \"$@\" > " + outFile + "\ncat >> " + outFile + "\n"
	bin := filepath.Join(dir, "locket")
	if err := os.WriteFile(bin, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	c := &Client{Binary: bin}
	if err := c.Add("TEST_NAME", "test-value"); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	if !strings.Contains(got, "add TEST_NAME --stdin") {
		t.Errorf("wrong args: %q", got)
	}
	if !strings.Contains(got, "test-value") {
		t.Errorf("secret not piped to stdin: %q", got)
	}
}

func TestAdd_FailureIncludesStderr(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell stub requires POSIX sh")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "locket")
	script := "#!/bin/sh\necho 'vault is locked' >&2\nexit 1\n"
	if err := os.WriteFile(bin, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	c := &Client{Binary: bin}
	err := c.Add("X", "y")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "vault is locked") {
		t.Errorf("stderr not surfaced: %v", err)
	}
}
