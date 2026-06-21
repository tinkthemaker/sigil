# Sigil

[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

Secrets discovery and remediation tool for developers.

> Find secrets. Store them safely. Never commit them again.

---

## Install

```bash
go install github.com/tinkthemaker/sigil@latest
```

Requires Go 1.25+.

---

## Quick Start

```bash
sigil                          # Launch the interactive TUI (scans current dir)
sigil scan .                   # Scan and print findings to terminal
sigil scan . --fix             # Interactive remediation (review, store, export)
```

No configuration required. Sigil respects your `.gitignore` and skips binaries,
test files, and lockfiles out of the box.

---

## Commands

```bash
sigil                          # Launch the interactive TUI (scans current dir)
sigil scan [path]              # Scan directory, print findings
sigil scan [path] --json -     # JSON report to stdout (pipe to jq)
sigil scan [path] --json file  # JSON report to file
sigil scan [path] --md -       # Markdown report to stdout
sigil scan [path] --md file    # Markdown report to file
sigil scan [path] --exit-code  # Exit non-zero if critical findings
sigil scan [path] --fix        # Interactive TUI: review, remediate, export
sigil scan [path] --config F   # Override .sigil.yaml location
sigil hook install             # Install git pre-commit hook
sigil hook uninstall           # Remove git pre-commit hook
sigil --version
sigil --help
sigil scan --help
sigil hook --help
```

**Exit codes:** 0 clean, 1 critical findings (with `--exit-code`), 2 operational error.

---

## Interactive Mode

`sigil scan . --fix` opens a four-screen TUI:

1. **scan** — edit the path, rescan, watch the spinner earn its keep
2. **review** — scrollable findings list with severity tags, details panel, ignore toggle
3. **remediate** — stores the secret in [locket](https://github.com/tinkthemaker/locket) under a suggested name (`CONFIG_OPENAI_API_KEY`); if locket isn't installed, sigil shows install instructions and the exact command to run yourself
4. **summary** — counts by severity and status, one-key JSON/Markdown export

After storing a secret in locket, sigil shows a replacement hint with the file
location and a language-aware lookup (e.g. `os.environ["NAME"]` for Python,
`process.env.NAME` for JavaScript).

Secrets are always masked on screen, in terminal output, and in reports.
Sigil never modifies your files and never touches the network.

---

## Configuration

### `.sigil.yaml`

Place a `.sigil.yaml` in your project root to exclude paths from scanning.
Uses `.gitignore` glob syntax.

```yaml
ignore:
  - vendor/
  - "*.generated.go"
  - "**/fixtures/**"
  - migrations/*.sql
```

Sigil auto-discovers `.sigil.yaml` by walking up from the scan target to the
repository root. Override the location with `--config FILE`.

### Ignore Precedence

Sigil layers ignore rules from multiple sources (last match wins, mirroring git):

1. Root `.gitignore`
2. `.git/info/exclude`
3. Nested `.gitignore` files in subdirectories
4. `.sigil.yaml` config

---

## Patterns

Sigil detects these secret types:

| Pattern | Severity |
|---------|----------|
| AWS Access Key ID | Critical |
| AWS Secret Access Key | Critical |
| GitHub PAT (classic / fine-grained) | Critical |
| OpenAI API Key | Critical |
| Private Key | Critical |
| Generic API Key | High |
| Generic Secret / Password | High |
| Bearer Token | High |
| Slack Token | High |

Detection is deterministic regex. The AWS Secret pattern requires canonical
key names (`aws_secret_access_key`, `aws_secret_key`, `secret_access_key`)
to avoid false positives on hashes and configuration values.

Scans skip binaries, test files (`*.test.*`, `_test.go`), `.example` files,
lockfiles (`go.sum`, `package-lock.json`, etc.), and `test/` directories.

---

## Pre-commit Hook

```bash
sigil hook install
```

Blocks commits containing **critical** findings. High and below warn but
allow. Uninstall any time with `sigil hook uninstall`.

---

## CI Integration

```bash
# Fail the build on critical secrets
sigil scan . --exit-code

# JSON report for automated processing
sigil scan . --json - | jq '.summary.critical'

# Use a CI-specific config
sigil scan . --config ci-sigil.yaml --exit-code
```

---

## License

MIT
