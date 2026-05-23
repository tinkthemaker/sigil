package locket

import (
	"fmt"
	"os/exec"
)

// Client shells out to the locket CLI.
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

// Add stores a secret in locket non-interactively.
func (c *Client) Add(name, value string) error {
	cmd := exec.Command(c.Binary, "add", name, "--stdin")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	go func() {
		stdin.Write([]byte(value))
		stdin.Close()
	}()
	return cmd.Run()
}

// ManualCommand returns the shell command for manual execution.
func (c *Client) ManualCommand(name, value string) string {
	return fmt.Sprintf("echo '%s' | locket add %s --stdin", value, name)
}
