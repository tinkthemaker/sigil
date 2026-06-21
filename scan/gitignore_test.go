package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGitignore_Rules(t *testing.T) {
	tmp := t.TempDir()
	gitignore := `# comment
*.log
/secrets.txt
build/
docs/**/draft.txt
!keep.log
`
	if err := os.WriteFile(filepath.Join(tmp, ".gitignore"), []byte(gitignore), 0644); err != nil {
		t.Fatal(err)
	}
	il := loadGitignore(tmp)

	cases := []struct {
		rel   string
		isDir bool
		want  bool
	}{
		{"app.log", false, true},
		{"nested/deep/app.log", false, true},
		{"keep.log", false, false}, // negated
		{"secrets.txt", false, true},
		{"nested/secrets.txt", false, false}, // anchored to root
		{"build", true, true},
		{"build", false, false}, // dir-only pattern
		{"docs/a/b/draft.txt", false, true},
		{"docs/draft.txt", false, true},
		{"main.go", false, false},
	}
	for _, c := range cases {
		if got := il.Ignored(c.rel, c.isDir); got != c.want {
			t.Errorf("Ignored(%q, dir=%v) = %v, want %v", c.rel, c.isDir, got, c.want)
		}
	}
}

func TestGitignore_Missing(t *testing.T) {
	il := loadGitignore(t.TempDir())
	if il.Ignored("anything.go", false) {
		t.Error("empty ignore list should ignore nothing")
	}
}

func TestScanner_RespectsGitignore(t *testing.T) {
	tmp := t.TempDir()
	secret := `api_key = "AKIAIOSFODNN7EXAMPLE"` + "\n"

	if err := os.WriteFile(filepath.Join(tmp, ".gitignore"), []byte("ignored.py\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "ignored.py"), []byte(secret), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "tracked.py"), []byte(secret), 0644); err != nil {
		t.Fatal(err)
	}

	findings, err := NewScanner().Scan(tmp)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range findings {
		if filepath.Base(f.File) == "ignored.py" {
			t.Error("scanner reported a finding in a gitignored file")
		}
	}
	var foundTracked bool
	for _, f := range findings {
		if filepath.Base(f.File) == "tracked.py" {
			foundTracked = true
		}
	}
	if !foundTracked {
		t.Error("scanner missed the finding in tracked.py")
	}
}

func TestScanner_SkipsBinary(t *testing.T) {
	tmp := t.TempDir()
	data := append([]byte{0x00, 0x01, 0x02}, []byte(`AKIAIOSFODNN7EXAMPLE`)...)
	if err := os.WriteFile(filepath.Join(tmp, "blob.bin"), data, 0644); err != nil {
		t.Fatal(err)
	}
	findings, err := NewScanner().Scan(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Errorf("expected binary file to be skipped, got %d findings", len(findings))
	}
}

func TestFinding_Masked(t *testing.T) {
	f := Finding{Match: "AKIAIOSFODNN7EXAMPLE"}
	m := f.Masked()
	if m == f.Match {
		t.Error("Masked returned the raw secret")
	}
	if len(m) < 8 || m[:4] != "AKIA" {
		t.Errorf("unexpected mask: %q", m)
	}

	short := Finding{Match: "tiny"}
	if short.Masked() != "****" {
		t.Errorf("short secrets should be fully masked, got %q", short.Masked())
	}
}
