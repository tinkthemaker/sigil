package scan

import (
	"os"
	"path/filepath"
	"testing"
)

// testSecret is a password assignment that reliably matches the Generic
// Secret pattern (password + value >= 8 chars of allowed chars).
const testSecret = "password = \"supersecretpass123\"\n"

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
	il := loadGitignoreAt(tmp)

	cases := []struct {
		rel   string
		isDir bool
		want  bool
	}{
		{"app.log", false, true},
		{"nested/deep/app.log", false, true},
		{"keep.log", false, false},      // negated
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
	il := loadGitignoreAt(t.TempDir())
	if il.Ignored("anything.go", false) {
		t.Error("empty ignore list should ignore nothing")
	}
}

func TestScanner_RespectsGitignore(t *testing.T) {
	tmp := t.TempDir()

	if err := os.WriteFile(filepath.Join(tmp, ".gitignore"), []byte("ignored.py\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "ignored.py"), []byte(testSecret), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "tracked.py"), []byte(testSecret), 0644); err != nil {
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
	data := append([]byte{0x00, 0x01, 0x02}, []byte(testSecret)...)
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
	f := Finding{Match: "AKIAIO...MPLE"}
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

func TestScanner_NestedGitignore(t *testing.T) {
	tmp := t.TempDir()

	// Root .gitignore: ignore root-level file
	os.WriteFile(filepath.Join(tmp, ".gitignore"), []byte("ignored.py\n"), 0644)
	os.WriteFile(filepath.Join(tmp, "ignored.py"), []byte(testSecret), 0644)
	os.WriteFile(filepath.Join(tmp, "tracked.py"), []byte(testSecret), 0644)

	// Nested .gitignore in sub/
	os.MkdirAll(filepath.Join(tmp, "sub"), 0755)
	os.WriteFile(filepath.Join(tmp, "sub", ".gitignore"), []byte("nested.go\n"), 0644)
	os.WriteFile(filepath.Join(tmp, "sub", "nested.go"), []byte(testSecret), 0644)
	os.WriteFile(filepath.Join(tmp, "sub", "visible.go"), []byte(testSecret), 0644)

	findings, err := NewScanner().Scan(tmp)
	if err != nil {
		t.Fatal(err)
	}

	for _, f := range findings {
		base := filepath.Base(f.File)
		if base == "ignored.py" {
			t.Error("root .gitignore should have skipped ignored.py")
		}
		if base == "nested.go" {
			t.Error("nested .gitignore should have skipped sub/nested.go")
		}
	}

	var foundTracked, foundVisible bool
	for _, f := range findings {
		switch filepath.Base(f.File) {
		case "tracked.py":
			foundTracked = true
		case "visible.go":
			foundVisible = true
		}
	}
	if !foundTracked {
		t.Error("missed tracked.py")
	}
	if !foundVisible {
		t.Error("missed sub/visible.go")
	}
}

func TestScanner_GitInfoExclude(t *testing.T) {
	tmp := t.TempDir()

	os.MkdirAll(filepath.Join(tmp, ".git", "info"), 0755)
	os.WriteFile(filepath.Join(tmp, ".git", "info", "exclude"), []byte("excluded.py\n"), 0644)
	os.WriteFile(filepath.Join(tmp, "excluded.py"), []byte(testSecret), 0644)
	os.WriteFile(filepath.Join(tmp, "visible.py"), []byte(testSecret), 0644)

	findings, err := NewScanner().Scan(tmp)
	if err != nil {
		t.Fatal(err)
	}

	for _, f := range findings {
		if filepath.Base(f.File) == "excluded.py" {
			t.Error(".git/info/exclude should have skipped excluded.py")
		}
	}

	var foundVisible bool
	for _, f := range findings {
		if filepath.Base(f.File) == "visible.py" {
			foundVisible = true
		}
	}
	if !foundVisible {
		t.Error("missed visible.py")
	}
}

func TestScanner_MarkdownNotSkipped(t *testing.T) {
	tmp := t.TempDir()
	secret := "aws_secret_access_key = \"" + fakeAWSSecret + "\"\n"
	os.WriteFile(filepath.Join(tmp, "README.md"), []byte(secret), 0644)

	findings, err := NewScanner().Scan(tmp)
	if err != nil {
		t.Fatal(err)
	}

	var foundInMD bool
	for _, f := range findings {
		if filepath.Base(f.File) == "README.md" {
			foundInMD = true
		}
	}
	if !foundInMD {
		t.Error("expected findings in README.md after removing .md blanket skip")
	}
}
