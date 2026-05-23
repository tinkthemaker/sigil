package hook

import (
	"fmt"
	"os"
	"path/filepath"
)

// Install writes the pre-commit hook to .git/hooks/pre-commit.
func Install() error {
	gitDir := ".git"
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		return fmt.Errorf("not a git repository")
	}

	hookPath := filepath.Join(gitDir, "hooks", "pre-commit")
	if err := os.WriteFile(hookPath, []byte(hookScript), 0755); err != nil {
		return err
	}
	fmt.Println("pre-commit hook installed to", hookPath)
	return nil
}

// Uninstall removes the pre-commit hook.
func Uninstall() error {
	hookPath := filepath.Join(".git", "hooks", "pre-commit")
	if err := os.Remove(hookPath); err != nil {
		return fmt.Errorf("failed to remove hook: %w", err)
	}
	fmt.Println("pre-commit hook removed")
	return nil
}
