package scan

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config holds parsed .sigil.yaml settings.
type Config struct {
	Ignore []string `yaml:"ignore"`
}

// ignoreRules converts the config's ignore patterns into parsed ignoreRules,
// reusing the same parser as .gitignore.
func (c *Config) ignoreRules() []ignoreRule {
	if c == nil {
		return nil
	}
	var rules []ignoreRule
	for _, line := range c.Ignore {
		r := parseIgnoreLine(line)
		if r.pattern != "" {
			rules = append(rules, r)
		}
	}
	return rules
}

// LoadConfig parses a .sigil.yaml file from the given path.
// Returns nil config (no error) if the file does not exist.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}

	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}

	// Warn on unknown top-level keys (forward compatibility)
	for k := range raw {
		if k != "ignore" {
			fmt.Fprintf(os.Stderr, "warning: %s: unknown key %q (ignored)\n", path, k)
		}
	}

	return &c, nil
}

// LoadConfigFile loads config from an explicit path. If the file does not
// exist, it is an error (unlike auto-discovery, which silently skips).
func LoadConfigFile(path string) (*Config, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("config file not found: %s", path)
	}
	return LoadConfig(path)
}

// DiscoverConfig searches for .sigil.yaml starting from scanRoot and walking
// up parent directories. Stops when the file is found, a .git directory is
// encountered (repo root), or the filesystem root is reached.
// Returns nil config (no error) if no file is found.
func DiscoverConfig(scanRoot string) (*Config, error) {
	abs, err := filepath.Abs(scanRoot)
	if err != nil {
		return nil, err
	}

	dir := abs
	for {
		candidate := filepath.Join(dir, ".sigil.yaml")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return LoadConfig(candidate)
		}

		// Stop at .git directory (repo root)
		gitDir := filepath.Join(dir, ".git")
		if info, err := os.Stat(gitDir); err == nil && info.IsDir() {
			return nil, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break // filesystem root
		}
		dir = parent
	}
	return nil, nil
}

// formatConfigPath returns the relative path of a file for display.
func formatConfigPath(path string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return path
	}
	rel, err := filepath.Rel(cwd, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return path
	}
	return rel
}
