package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/tinkthemaker/sigil/scan"
)

// replacementHint returns a guidance message shown after a secret is stored
// in locket. It tells the user where the secret still lives in source and
// suggests a language-aware way to replace it with a reference.
func replacementHint(f scan.Finding, locketName string) string {
	lang := detectLanguage(f.File)
	lookup := envLookup(lang, locketName)

	return fmt.Sprintf("◆ stored in locket as %s · replace %s:%d with %s",
		locketName, shortPath(f.File), f.Line, lookup)
}

func detectLanguage(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".py":
		return "python"
	case ".js", ".jsx", ".mjs", ".cjs":
		return "node"
	case ".ts", ".tsx":
		return "node"
	case ".go":
		return "go"
	case ".rb":
		return "ruby"
	case ".java", ".kt", ".scala":
		return "jvm"
	case ".rs":
		return "rust"
	case ".env":
		return "dotenv"
	case ".sh", ".bash", ".zsh":
		return "shell"
	}
	base := strings.ToLower(filepath.Base(path))
	if base == ".env" {
		return "dotenv"
	}
	return ""
}

func envLookup(lang, name string) string {
	switch lang {
	case "python":
		return fmt.Sprintf("os.environ[%q]", name)
	case "node":
		return fmt.Sprintf("process.env.%s", name)
	case "go":
		return fmt.Sprintf("os.Getenv(%q)", name)
	case "ruby":
		return fmt.Sprintf("ENV[%q]", name)
	case "rust":
		return fmt.Sprintf("env!(%q)", name)
	case "dotenv":
		return fmt.Sprintf("reference %s from your env loader", name)
	case "shell":
		return fmt.Sprintf("$%s", name)
	case "jvm":
		return fmt.Sprintf("System.getenv(%q)", name)
	}
	return fmt.Sprintf("a reference to %s", name)
}

func shortPath(path string) string {
	parts := strings.Split(filepath.ToSlash(path), "/")
	if len(parts) <= 2 {
		return path
	}
	return parts[len(parts)-2] + "/" + parts[len(parts)-1]
}
