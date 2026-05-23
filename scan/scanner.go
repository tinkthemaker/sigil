package scan

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// Scanner walks a directory and finds secrets.
type Scanner struct {
	Patterns []Pattern
}

// NewScanner creates a scanner with default patterns.
func NewScanner() *Scanner {
	return &Scanner{Patterns: DefaultPatterns()}
}

// Scan walks the given path and returns all findings.
func (s *Scanner) Scan(root string) ([]Finding, error) {
	var findings []Finding

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip unreadable
		}
		if info.IsDir() {
			if shouldSkipDir(path) {
				return filepath.SkipDir
			}
			return nil
		}
		if shouldSkipFile(path) {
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

func shouldSkipFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".ico", ".svg", ".woff", ".woff2", ".ttf", ".eot":
		return true
	}
	base := filepath.Base(path)
	if strings.Contains(base, ".test.") || strings.HasSuffix(base, ".example") || strings.HasSuffix(base, ".md") {
		return true
	}
	if strings.HasPrefix(path, "test/") || strings.Contains(path, "/test/") {
		return true
	}
	return false
}

func (s *Scanner) scanFile(path string) ([]Finding, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var findings []Finding
	scanner := bufio.NewScanner(f)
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
