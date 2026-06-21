package scan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfig_LoadValid(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, ".sigil.yaml")
	content := "ignore:\n  - vendor/\n  - \"*.generated.go\"\n  - \"**/fixtures/**\"\n"
	os.WriteFile(path, []byte(content), 0644)

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg == nil {
		t.Fatal("expected config, got nil")
	}
	if len(cfg.Ignore) != 3 {
		t.Errorf("expected 3 ignore rules, got %d", len(cfg.Ignore))
	}
}

func TestConfig_LoadMalformed(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, ".sigil.yaml")
	os.WriteFile(path, []byte("ignore: [unclosed\n"), 0644)

	_, err := LoadConfig(path)
	if err == nil {
		t.Fatal("expected error for malformed YAML")
	}
	if !strings.Contains(err.Error(), "parsing") {
		t.Errorf("expected 'parsing' in error, got: %v", err)
	}
}

func TestConfig_NoFile(t *testing.T) {
	cfg, err := LoadConfig(filepath.Join(t.TempDir(), ".sigil.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg != nil {
		t.Error("expected nil config for missing file")
	}
}

func TestConfig_LoadFileExplicit_Missing(t *testing.T) {
	_, err := LoadConfigFile("/nonexistent/.sigil.yaml")
	if err == nil {
		t.Fatal("expected error for missing explicit config")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected 'not found' in error, got: %v", err)
	}
}

func TestConfig_Discover_WalkUp(t *testing.T) {
	tmp := t.TempDir()
	sigilYaml := filepath.Join(tmp, ".sigil.yaml")
	os.WriteFile(sigilYaml, []byte("ignore:\n  - vendor/\n"), 0644)

	sub := filepath.Join(tmp, "src", "api")
	os.MkdirAll(sub, 0755)

	cfg, err := DiscoverConfig(sub)
	if err != nil {
		t.Fatal(err)
	}
	if cfg == nil {
		t.Fatal("expected to discover config from parent directory")
	}
	if len(cfg.Ignore) != 1 {
		t.Errorf("expected 1 ignore rule, got %d", len(cfg.Ignore))
	}
}

func TestConfig_Discover_StopsAtGitRoot(t *testing.T) {
	tmp := t.TempDir()
	parentYaml := filepath.Join(tmp, ".sigil.yaml")
	os.WriteFile(parentYaml, []byte("ignore:\n  - should-not-find/\n"), 0644)

	repo := filepath.Join(tmp, "myrepo")
	os.MkdirAll(filepath.Join(repo, ".git"), 0755)
	os.MkdirAll(filepath.Join(repo, "src"), 0755)

	cfg, err := DiscoverConfig(filepath.Join(repo, "src"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg != nil {
		t.Error("should not discover config above .git root")
	}
}

func TestConfig_Discover_NoFile(t *testing.T) {
	tmp := t.TempDir()
	os.MkdirAll(filepath.Join(tmp, "sub"), 0755)
	cfg, err := DiscoverConfig(filepath.Join(tmp, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg != nil {
		t.Error("expected nil config when no .sigil.yaml exists")
	}
}

func TestScanner_ConfigIgnores(t *testing.T) {
	tmp := t.TempDir()
	secret := "password = \"supersecretpass123\"\n"

	os.WriteFile(filepath.Join(tmp, "vendor"), []byte(secret), 0644)
	os.WriteFile(filepath.Join(tmp, "visible.go"), []byte(secret), 0644)

	cfgPath := filepath.Join(tmp, ".sigil.yaml")
	os.WriteFile(cfgPath, []byte("ignore:\n  - vendor\n"), 0644)

	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}

	scanner := NewScanner()
	scanner.Config = cfg
	findings, err := scanner.Scan(tmp)
	if err != nil {
		t.Fatal(err)
	}

	for _, f := range findings {
		if filepath.Base(f.File) == "vendor" {
			t.Error("config ignore should have skipped 'vendor'")
		}
	}

	var foundVisible bool
	for _, f := range findings {
		if filepath.Base(f.File) == "visible.go" {
			foundVisible = true
		}
	}
	if !foundVisible {
		t.Error("missed visible.go")
	}
}

func TestConfig_UnknownKeyWarns(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, ".sigil.yaml")
	os.WriteFile(path, []byte("ignore:\n  - foo\nunknown_key: bar\n"), 0644)

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg == nil || len(cfg.Ignore) != 1 {
		t.Errorf("expected 1 ignore rule despite unknown key, got cfg=%v", cfg)
	}
}
