package scan

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
)

// maxLineBytes is the largest single line the scanner will read. Minified
// bundles and lockfiles can exceed bufio's 64KB default.
const maxLineBytes = 1024 * 1024

// Scanner walks a directory and finds secrets.
type Scanner struct {
	Patterns []Pattern
}

// NewScanner creates a scanner with default patterns.
func NewScanner() *Scanner {
	return &Scanner{Patterns: DefaultPatterns()}
}

// Scan walks the given path and returns all findings. The root's .gitignore
// is respected; ignored files and directories are never read.
func (s *Scanner) Scan(root string) ([]Finding, error) {
	var findings []Finding
	ignores := loadGitignore(root)

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip unreadable
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil || rel == "." {
			return nil
		}
		rel = filepath.ToSlash(rel)

		if info.IsDir() {
			if shouldSkipDir(path) || ignores.Ignored(rel, true) {
				return filepath.SkipDir
			}
			return nil
		}
		if shouldSkipFile(rel) || ignores.Ignored(rel, false) {
			return nil
		}

		fileFindings, err := s.scanFile(path)
		if err != nil {
			return nil // skip unparseable
		}
		findings = append(findings, fileFindings...)
		return nil
	})

	return findings, err
}

func shouldSkipDir(path string) bool {
	base := filepath.Base(path)
	switch base {
	case ".git", "node_modules", "vendor", ".venv", "venv", "__pycache__", ".pytest_cache", "dist", "build":
		return true
	}
	return false
}

func shouldSkipFile(rel string) bool {
	ext := strings.ToLower(filepath.Ext(rel))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".ico", ".svg", ".woff", ".woff2", ".ttf", ".eot",
		".zip", ".gz", ".tar", ".jar", ".exe", ".dll", ".so", ".dylib", ".pdf":
		return true
	}
	base := filepath.Base(rel)
	if strings.Contains(base, ".test.") || strings.HasSuffix(base, "_test.go") ||
		strings.HasSuffix(base, ".example") || strings.HasSuffix(base, ".md") {
		return true
	}
	// lockfiles hold checksums, not secrets
	switch base {
	case "go.sum", "package-lock.json", "yarn.lock", "pnpm-lock.yaml", "Cargo.lock", "poetry.lock", "composer.lock", "Gemfile.lock":
		return true
	}
	if strings.HasPrefix(rel, "test/") || strings.Contains(rel, "/test/") {
		return true
	}
	return false
}

// isBinary sniffs leading bytes for NUL, the same heuristic git uses.
func isBinary(buf []byte) bool {
	return bytes.IndexByte(buf, 0) != -1
}

func (s *Scanner) scanFile(path string) ([]Finding, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	sniff := make([]byte, 512)
	n, _ := f.Read(sniff)
	if isBinary(sniff[:n]) {
		return nil, nil
	}
	if _, err := f.Seek(0, 0); err != nil {
		return nil, err
	}

	var findings []Finding
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), maxLineBytes)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		for _, p := range s.Patterns {
			matches := p.Regex.FindAllStringIndex(line, -1)
			for _, m := range matches {
				findings = append(findings, Finding{
					File:       path,
					Line:       lineNum,
					Column:     m[0] + 1,
					Match:      line[m[0]:m[1]],
					Pattern:    p.Name,
					Severity:   p.Severity,
					Confidence: p.Confidence,
				})
			}
		}
	}

	return findings, scanner.Err()
}
