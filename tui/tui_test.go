package tui

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/textinput"
	"github.com/tinkthemaker/sigil/scan"
)

func testModel() Model {
	pi := textinput.New()
	pi.SetValue(".")
	ni := textinput.New()
	ni.SetValue("CONFIG_AWS_ACCESS_KEY_ID")

	return Model{
		version:   "0.2.0",
		pathInput: pi,
		nameInput: ni,
		width:     100,
		height:    30,
		items: []item{
			{finding: scan.Finding{File: "config.py", Line: 1, Column: 8,
				Match: "AKIAIO...MPLE", Pattern: "AWS Access Key ID",
				Severity: scan.SeverityCritical, Confidence: 95}},
			{finding: scan.Finding{File: "app.js", Line: 8, Column: 3,
				Match: "password = hunter2hunter2", Pattern: "Generic Secret",
				Severity: scan.SeverityHigh, Confidence: 50}, status: statusIgnored},
		},
	}
}

func TestViews_RenderWithoutRawSecrets(t *testing.T) {
	m := testModel()
	m.scanned = true
	m.target = 0
	m.details = true

	for name, view := range map[string]string{
		"scan":      m.scanView(),
		"review":    m.reviewView(),
		"remediate": m.remediateView(),
		"summary":   m.summaryView(),
	} {
		if view == "" {
			t.Errorf("%s view rendered empty", name)
		}
		if strings.Contains(view, "AKIAIO...MPLE") {
			t.Errorf("%s view leaks the raw secret", name)
		}
	}

	if !strings.Contains(m.reviewView(), "config.py:1") {
		t.Error("review view missing finding location")
	}
	if !strings.Contains(m.remediateView(), "CONFIG_AWS_ACCESS_KEY_ID") {
		t.Error("remediate view missing suggested name")
	}
}

func TestSuggestName(t *testing.T) {
	cases := map[scan.Finding]string{
		{File: "config.py", Pattern: "OpenAI API Key"}:        "CONFIG_OPENAI_API_KEY",
		{File: "sub/app.js", Pattern: "GitHub PAT (classic)"}: "APP_GITHUB_PAT_CLASSIC",
		{File: ".env", Pattern: "Generic Secret"}:             "ENV_GENERIC_SECRET",
	}
	for f, want := range cases {
		if got := suggestName(f); got != want {
			t.Errorf("suggestName(%s, %s) = %q, want %q", f.File, f.Pattern, got, want)
		}
	}
}

func TestClampScroll(t *testing.T) {
	m := testModel()
	m.height = 12
	m.cursor = 1
	m.clampScroll()
	if m.offset > m.cursor {
		t.Errorf("offset %d left cursor %d off screen", m.offset, m.cursor)
	}
}

func TestReplacementHint(t *testing.T) {
	f := scan.Finding{File: "src/config.py", Line: 3, Pattern: "AWS Secret Access Key"}
	hint := replacementHint(f, "MY_SECRET")

	if !strings.Contains(hint, "MY_SECRET") {
		t.Error("hint should contain the locket name")
	}
	if !strings.Contains(hint, "config.py:3") {
		t.Error("hint should contain the file location")
	}
	if !strings.Contains(hint, "os.environ") {
		t.Error("hint should suggest python env lookup for .py files")
	}
}

func TestReplacementHint_JavaScript(t *testing.T) {
	f := scan.Finding{File: "app.js", Line: 5}
	hint := replacementHint(f, "API_KEY")
	if !strings.Contains(hint, "process.env.API_KEY") {
		t.Error("hint should suggest process.env for .js files")
	}
}

func TestReplacementHint_UnknownLang(t *testing.T) {
	f := scan.Finding{File: "config.xyz", Line: 1}
	hint := replacementHint(f, "FOO")
	if !strings.Contains(hint, "FOO") {
		t.Error("hint should contain locket name even for unknown langs")
	}
}
