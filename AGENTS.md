# AGENTS.md — Sigil

Guidance for any AI coding agent working on Sigil. Read this fully before changing anything.

If a request contradicts this document, **flag the conflict instead of silently doing the bigger thing.**

---

## 1. Mission

Sigil is a secrets discovery and remediation tool for developers. It scans codebases for hardcoded secrets (API keys, tokens, passwords), reports findings with source location, and optionally replaces them with references to **locket** — the user's encrypted vault.

> Find secrets. Store them safely. Never commit them again.

---

## 2. Scope (v0.2)

### What v0.1 IS:
- Go CLI that scans directories for secret patterns
- Deterministic regex pattern matching (no ML, no entropy)
- Source location reporting (file, line, column)
- Severity scoring (Critical, High, Medium, Low)
- Integration with **locket** via shell-out (`locket add NAME --stdin`)
- Charm Bubble Tea TUI for interactive review and remediation
- Pre-commit hook support (`sigil hook install`)
- JSON report output for CI integration

### What v0.2 adds:
- `.sigil.yaml` config file for ignoring paths/patterns (exclusions only, not custom patterns)
- Nested `.gitignore` support (subdirectory `.gitignore` + `.git/info/exclude`)
- `--config` flag to override config file location
- `--json -` / `--md -` for stdout output (pipe-friendly)
- Colored CLI output (respects `NO_COLOR`, disabled when piped)
- Upgraded TUI text inputs (paste, cursor movement, word deletion via bubbles/textinput)
- Locket onboarding guidance in TUI remediation screen
- Next-steps hint after locket storage (language-aware replacement suggestion)
- Tightened AWS Secret pattern (exact key names, not fuzzy proximity)
- Structured `--help` for all subcommands
- Exit code semantics: 0 clean, 1 critical findings, 2 operational error

### What is NOT:
- A secrets manager (that's locket)
- Network-based discovery (that's SepulchrynScan)
- Detection rule authoring (that's detectsmith)
- Web dashboard
- ML/entropy-based detection
- Git history scanning (only working tree)
- Cloud provider secret scanning (AWS IAM, Azure KV, etc.)
- Automatic rotation or revocation

---

## 3. Architecture

```
sigil/
├── main.go              # CLI dispatch
├── scan/
│   ├── scanner.go       # Directory walker + pattern matcher
│   ├── patterns.go      # Built-in regex patterns
│   ├── finding.go       # Finding model
│   └── scanner_test.go
├── locket/
│   ├── client.go        # Shell out to locket CLI
│   └── client_test.go
├── report/
│   ├── json.go          # JSON report writer
│   ├── markdown.go      # Markdown summary
│   └── report_test.go
├── hook/
│   ├── install.go       # Git pre-commit hook installer
│   └── hook.go          # Hook script template
├── tui/
│   ├── tui.go           # Bubble Tea TUI
│   ├── styles.go        # Lipgloss styling
│   └── screens.go       # Screen definitions
└── README.md
```

**Max 3,000 lines including tests.** Five packages: `scan`, `locket`, `tui`, `report`, `hook`. `report` and `hook` logic stays small and lives in their own packages.

---

## 4. CLI Surface

```
sigil                      # No args: launch the interactive TUI (end-user default)
sigil scan [path]          # Scan directory, print findings
sigil scan [path] --json - # JSON report to stdout (pipe-friendly)
sigil scan [path] --json F # JSON report to file
sigil scan [path] --md -   # Markdown report to stdout
sigil scan [path] --md F   # Markdown report to file
sigil scan [path] --config F  # Override .sigil.yaml location
sigil scan [path] --fix    # Interactive: suggest locket storage
sigil scan [path] --exit-code  # Exit 1 if critical, 2 on error
sigil hook install         # Install git pre-commit hook
sigil hook uninstall       # Remove git pre-commit hook
sigil --help
sigil scan --help
sigil hook --help
sigil --version
```

Exit codes: 0 clean, 1 critical findings (with --exit-code), 2 operational error.

Do NOT add `sigil add`, `sigil list`, `sigil rm`, `sigil edit` — locket handles storage.

---

## 5. Pattern Matching

Deterministic regex only. Patterns defined in `scan/patterns.go`.

| Pattern | Example | Severity |
|---------|---------|----------|
| AWS Access Key ID | `AKIAIO...MPLE` | Critical |
| AWS Secret Access Key | `aws_secret_access_key = ***` | Critical |
| GitHub PAT (classic) | `***` | Critical |
| GitHub PAT (fine-grained) | `github_pat_xxx` | Critical |
| Generic API Key | `api_key`, `apikey`, `api-key` + value | High |
| Generic Secret | `secret`, `password`, `passwd`, `pwd` + value | High |
| Bearer Token | `Bearer eyJ...` | High |
| Private Key Header | `-----BEGIN RSA PRIVATE KEY-----` | Critical |
| Slack Token | `xoxb-`, `xoxp-`, `xoxa-` | High |
| OpenAI API Key | `sk-` + 48 chars | Critical |

The AWS Secret pattern requires canonical key names (`aws_secret_access_key`,
`aws_secret_key`, `secret_access_key`) — not fuzzy proximity to the word "aws."
This prevents false positives on SHA1 hashes, HMAC signatures, and configuration
values that happen to sit near "aws_*" keys.

Patterns are a slice of structs. Config-driven exclusions (`.sigil.yaml`) ignore
paths; they do not define custom detection patterns.

---

## 6. TUI Screens (exactly 4)

1. **Scan** — path input, run scan, progress spinner
2. **Review** — scrollable list of findings; `r` remediate, `i` ignore, `d` details
3. **Remediate** — name suggestion + confirm; shells out to `locket add NAME --stdin`
4. **Summary** — count of found/remediated/ignored; export report

No fifth screen without strong justification.

---

## 7. Locket Integration

Sigil never touches encryption. It shells out:

```bash
# Store a secret non-interactively
echo "SECRET_VALUE" | locket add NAME --stdin
```

If locket is not installed or `--stdin` is unsupported, Sigil prints the manual command for the user.

---

## 8. Pre-commit Hook

Installs to `.git/hooks/pre-commit`:

```bash
#!/bin/sh
sigil scan . --exit-code
```

**Blocks only on Critical severity findings.** High/Medium/Low are warned but allowed.

Hardcoded ignores:
- `test/` directories
- `*.test.*` files
- `*.example` files
- `*.md` files

---

## 9. Tech Stack

| Choice | Why |
|--------|-----|
| Go 1.24+ | Single binary, fast scanning |
| `charmbracelet/bubbletea/v2` | TUI framework |
| `charmbracelet/lipgloss/v2` | Styling |
| `charmbracelet/bubbles/v2` | List, spinner, textinput |
| Standard `regexp` | Deterministic patterns |
| Standard `path/filepath` | Cross-platform walking |

No external scanning libraries. No `git` package — use `os/exec` for hook install.

---

## 10. UX Guidelines

- **No emojis.** Box-drawing only (`◆`, `→`, `·`).
- Friendly, lowercase copy.
- Help bar on every screen.
- Toast messages auto-clear (3s).
- Fixed mid-tone colors (light/dark safe).

---

## 11. Hard Rules

- Never commit real secrets in test fixtures.
- Never implement encryption — delegate to locket.
- Never scan outside the given path (no `..` traversal).
- Never modify files without explicit user confirmation.
- Respect `.gitignore` during scans.
- Never add network calls. Sigil is fully offline.

---

## 12. Verification

```bash
go build ./...
go vet ./...
go test ./...

# Manual tests
sigil scan .
sigil scan . --json
sigil hook install
```

---

## 13. Non-Goals

- Custom detection patterns via config (regex authoring)
- Entropy-based detection
- Git history scanning
- Cloud provider integrations
- Web dashboard
- VS Code extension
- GitHub Action
- Global user config (`~/.sigil/config.yaml`)
- Automatic file modification during remediation (post-locket replacement of source values)
