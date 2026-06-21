package scan

import (
	"os"
	"path"
	"path/filepath"
	"strings"
)

// ignoreRule is a single parsed .gitignore line.
type ignoreRule struct {
	pattern  string
	negate   bool
	dirOnly  bool
	anchored bool
}

// ignoreList holds parsed rules from a repository's root .gitignore.
// Standard library only — supports the common subset of gitignore syntax:
// comments, blank lines, negation (!), directory-only suffix (/), root
// anchoring (leading / or any inner /), * ? globs, and ** path wildcards.
type ignoreList struct {
	rules []ignoreRule
}

// loadGitignore parses .gitignore at root. Missing file yields an empty list.
func loadGitignore(root string) *ignoreList {
	il := &ignoreList{}
	data, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		return il
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		r := parseIgnoreLine(line)
		if r.pattern != "" {
			il.rules = append(il.rules, r)
		}
	}
	return il
}

// parseIgnoreLine converts a single gitignore line into an ignoreRule.
// Comments and blank lines yield a rule with an empty pattern.
func parseIgnoreLine(line string) ignoreRule {
	r := ignoreRule{pattern: line}
	if strings.HasPrefix(r.pattern, "!") {
		r.negate = true
		r.pattern = r.pattern[1:]
	}
	if strings.HasSuffix(r.pattern, "/") {
		r.dirOnly = true
		r.pattern = strings.TrimSuffix(r.pattern, "/")
	}
	if strings.HasPrefix(r.pattern, "/") {
		r.anchored = true
		r.pattern = r.pattern[1:]
	} else if strings.Contains(r.pattern, "/") {
		// per gitignore semantics, a slash anywhere anchors to root
		r.anchored = true
	}
	return r
}

// Ignored reports whether rel (slash-separated, relative to scan root)
// is excluded. Last matching rule wins, mirroring git behavior.
func (il *ignoreList) Ignored(rel string, isDir bool) bool {
	ignored := false
	for _, r := range il.rules {
		if r.matches(rel, isDir) {
			ignored = !r.negate
		}
	}
	return ignored
}

func (r ignoreRule) matches(rel string, isDir bool) bool {
	if r.dirOnly && !isDir {
		return false
	}
	if r.anchored {
		return pathMatch(r.pattern, rel)
	}
	// unanchored: match the basename, or the whole relative path
	if ok, _ := path.Match(r.pattern, path.Base(rel)); ok {
		return true
	}
	return pathMatch(r.pattern, rel)
}

// pathMatch matches a slash-separated glob against a slash-separated path,
// with ** matching zero or more whole segments.
func pathMatch(pattern, rel string) bool {
	return segMatch(strings.Split(pattern, "/"), strings.Split(rel, "/"))
}

func segMatch(ps, ss []string) bool {
	if len(ps) == 0 {
		return len(ss) == 0
	}
	if ps[0] == "**" {
		for i := 0; i <= len(ss); i++ {
			if segMatch(ps[1:], ss[i:]) {
				return true
			}
		}
		return false
	}
	if len(ss) == 0 {
		return false
	}
	if ok, err := path.Match(ps[0], ss[0]); err != nil || !ok {
		return false
	}
	return segMatch(ps[1:], ss[1:])
}
