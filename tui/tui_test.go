package tui

import (
	"strings"
	"testing"

	"github.com/tinkthemaker/sigil/scan"
)

func testModel() Model {
	return Model{
		version: "0.1.0",
		path:    ".",
		width:   100,
		height:  30,
		items: []item{
			{finding: scan.Finding{File: "config.py", Line: 1, Column: 8,
				Match: "AKIAIOSFODNN7EXAMPLE", Pattern: "AWS Access Key ID",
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
	m.name = suggestName(m.items[0].finding)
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
		if strings.Contains(view, "AKIAIOSFODNN7EXAMPLE") {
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
