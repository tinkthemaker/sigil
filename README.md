# Sigil

[![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

Secrets discovery and remediation tool for developers.

> Find secrets. Store them safely. Never commit them again.

---

## Install

```bash
go install github.com/tinkthemaker/sigil@latest
```

Requires Go 1.24+.

---

## Commands

```bash
sigil scan [path]              # Scan directory, print findings
sigil scan [path] --json file  # Output JSON report
sigil scan [path] --md file    # Output Markdown report
sigil scan [path] --exit-code  # Exit non-zero if critical findings
sigil hook install             # Install git pre-commit hook
sigil hook uninstall           # Remove git pre-commit hook
```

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

---

## Pre-commit Hook

Block commits with critical secrets:

```bash
sigil hook install
```

The hook scans staged files and exits non-zero if any **Critical** severity findings are found.

---

## Locket Integration

Sigil can remediate findings by storing them in [locket](https://github.com/tinkthemaker/locket):

```bash
echo "SECRET" | locket add aws_prod_key --stdin
```

---

## License

MIT
