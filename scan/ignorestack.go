package scan

import (
	"os"
	"path/filepath"
	"strings"
)

// ignoreLayer is a single source of ignore rules, scoped to a directory prefix.
type ignoreLayer struct {
	dir   string // relative dir (slash-separated), "" for root
	rules []ignoreRule
}

// ignoreStack holds multiple layers of ignore rules from .gitignore files,
// .git/info/exclude, and .sigil.yaml config. Layers from deeper directories
// take precedence (last match wins), mirroring git's behavior.
type ignoreStack struct {
	layers []ignoreLayer
}

// push adds a new layer of rules scoped to dir.
func (s *ignoreStack) push(dir string, rules []ignoreRule) {
	if len(rules) == 0 {
		return
	}
	s.layers = append(s.layers, ignoreLayer{dir: dir, rules: rules})
}

// pushList pushes all rules from an ignoreList as a single layer.
func (s *ignoreStack) pushList(dir string, il *ignoreList) {
	if il == nil || len(il.rules) == 0 {
		return
	}
	s.push(dir, il.rules)
}

// pushConfig pushes config ignore rules as a root-level layer.
func (s *ignoreStack) pushConfig(cfg *Config) {
	if cfg == nil {
		return
	}
	rules := cfg.ignoreRules()
	if len(rules) > 0 {
		s.layers = append(s.layers, ignoreLayer{dir: "", rules: rules})
	}
}

// ignored reports whether rel (slash-separated, relative to scan root) is
// excluded. Iterates all applicable layers; last matching rule wins.
func (s *ignoreStack) ignored(rel string, isDir bool) bool {
	ignored := false
	for _, layer := range s.layers {
		// Determine the path relative to this layer's directory
		layerRel := rel
		if layer.dir != "" {
			if rel == layer.dir || !strings.HasPrefix(rel, layer.dir+"/") {
				continue // not under this layer's scope
			}
			layerRel = strings.TrimPrefix(rel, layer.dir+"/")
		}
		for _, r := range layer.rules {
			if r.matches(layerRel, isDir) {
				ignored = !r.negate
			}
		}
	}
	return ignored
}

// loadGitignoreAt reads a .gitignore from dir, returning an ignoreList.
// Missing file yields an empty list.
func loadGitignoreAt(dir string) *ignoreList {
	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		return &ignoreList{}
	}
	il := &ignoreList{}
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

// loadGitInfoExclude reads .git/info/exclude, returning an ignoreList.
func loadGitInfoExclude(root string) *ignoreList {
	data, err := os.ReadFile(filepath.Join(root, ".git", "info", "exclude"))
	if err != nil {
		return &ignoreList{}
	}
	il := &ignoreList{}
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
