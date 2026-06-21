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

## Commands

```bash
sigil                          # Launch the interactive TUI (scans current dir)
sigil scan [path]              # Scan directory, print findings
sigil scan [path] --json file  # Output JSON report
sigil scan [path] --md file    # Output Markdown report
sigil scan [path] --exit-code  # Exit non-zero if critical findings
sigil scan [path] --fix        # Interactive TUI: review, remediate, export
sigil hook install             # Install git pre-commit hook
sigil hook uninstall           # Remove git pre-commit hook
sigil --version
sigil --help
```

---

## Interactive mode

`sigil scan . --fix` opens a four-screen TUI:

1. **scan** — edit the path, rescan, watch the spinner earn its keep
2. **review** — scrollable findings list with severity tags, details panel, ignore toggle
3. **remediate** — stores the secret in [locket](https://github.com/tinkthemaker/locket) under a suggested name (`CONFIG_OPENAI_API_KEY`); if locket isn't installed, sigil prints the exact command to run yourself
4. **summary** — counts by severity and status, one-key JSON/Markdown export

Secrets are always masked on screen, in terminal output, and in reports.
Sigil never modifies your files and never touches the network.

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

Detection is deterministic regex — no ML, no entropy guessing, no false
mystery. Scans respect your `.gitignore` and skip binaries, test files,
and anything in `test/` directories.

---

## Pre-commit hook

```bash
sigil hook install
```

Blocks commits containing **critical** findings. High and below warn but
allow. Uninstall any time with `sigil hook uninstall`.

---

## License

MIT
