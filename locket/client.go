package locket

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Client shells out to the locket CLI. Sigil never touches encryption.
type Client struct {
	Binary string // path to locket binary
}

// NewClient finds the locket binary in PATH.
func NewClient() *Client {
	return &Client{Binary: "locket"}
}

// IsAvailable checks if locket is installed.
func (c *Client) IsAvailable() bool {
	_, err := exec.LookPath(c.Binary)
	return err == nil
}

// Add stores a secret in locket non-interactively via stdin.
func (c *Client) Add(name, value string) error {
	cmd := exec.Command(c.Binary, "add", name, "--stdin")
	cmd.Stdin = strings.NewReader(value)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return fmt.Errorf("locket: %s", msg)
		}
		return fmt.Errorf("locket: %w", err)
	}
	return nil
}

// shellQuote single-quotes s for POSIX shells, escaping embedded quotes.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ManualCommand returns a copy-pasteable command for when locket is missing
// or its version lacks --stdin. printf avoids echo's portability quirks.
func (c *Client) ManualCommand(name, value string) string {
	return fmt.Sprintf("printf %%s %s | locket add %s --stdin", shellQuote(value), shellQuote(name))
}
