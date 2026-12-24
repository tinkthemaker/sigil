# Sigil v0.2 — Usability, Config, and Pattern Accuracy

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.

**Goal:** Make Sigil effortless to pick up and run: accurate patterns, helpful CLI, configurable ignores, and a smooth remediation loop.

**Repo:** `E:\Projects\Sigil` (tinkthemaker/sigil)

**Audited against:** commit `61acfcb` ("feat: sigil v0.1"), build/vet/test all green.

---

## How to Read This Plan

Each tier groups items by theme and dependency. Items are ordered so an implementer
working top-to-bottom never hits a "can't do this yet" stop. Every item has exact
file paths, acceptance criteria, and test targets. Tiers map to PRs.

---

## Status Baseline (what exists today)

- Single commit: `61acfcb`. Build, vet, and all tests pass.
- 18 Go files, ~1,800 lines including tests.
- 5 packages: `scan`, `locket`, `tui`, `report`, `hook`.
- 10 patterns (AWS Access Key, AWS Secret, GitHub PAT classic/fine-grained, Generic
  API Key, Generic Secret, Bearer Token, Private Key, Slack Token, OpenAI Key).
- `.gitignore` support: custom parser, root `.gitignore` only. 13 test cases.
- TUI: 4 screens (Scan, Review, Remediate, Summary). Character-by-character text
  input (no paste, no cursor). Spinner, toast messages, severity-coloured output.
- CLI: `scan`, `hook install/uninstall`, `--version`, `--help`.
- `scan --fix` already launches the TUI — the connection exists (see Tier 5 note).
- locket integration: shell-out for `locket add NAME --stdin`, manual fallback command.

---

## AGENTS.md Conflicts (must reconcile before coding)

The AGENTS.md defines a scope lock for v0.1. Several items in this plan intentionally
cross that boundary. **Update AGENTS.md first, then implement.**

| AGENTS.md section | Says | This plan does | Resolution |
|---|---|---|---|
| §2 "Scope Lock" | "Custom pattern config file" is NOT in scope | Adds `.sigil.yaml` config | Bump scope to v0.2, or move config into "What v0.1 IS" |
| §4 "CLI Surface (stable)" | "do not expand" | Adds `--config`, `--json` stdout, `--format` | Add new flags to §4 with stable/unstable labels |
| §5 "Pattern Matching" | "Patterns are a slice of structs. v0.2 may add custom config." | Tightens AWS pattern, adds config-driven ignores | Update §5 to note the AWS fix; config is for ignores only (patterns stay hardcoded) |
| §13 "Non-Goals" | Lists "Custom pattern config file" | The config file is for *ignores*, not custom patterns | Reword: "Custom detection patterns (regex authoring via config)" stays a non-goal; "Config-driven path exclusions" is now in scope |

**Action:** Before Tier 1, add a "v0.2 Scope Extension" section to AGENTS.md documenting
that `.sigil.yaml` ignore config, CLI UX flags, and pattern tightening are now in scope.
Custom regex patterns via config remain a non-goal.

---

## Tier 1 — Help & Exit Codes (no behavior change)

### T1.1 · Custom `sigil scan --help`

**Problem:** `sigil scan --help` prints Go's default flag dump — bare flag names with
no description header, no examples, no context. It looks like a debug output, not a
help screen.

**Files to touch:**
- Modify: `main.go` — `scanCmd()` function (lines 63-122)

**Approach:**
- Change `flag.NewFlagSet("scan", flag.ExitOnError)` to `flag.ContinueOnError`.
- Set `fs.Usage` to a custom function that prints a structured help block:

```
sigil scan — scan a directory for secrets

usage:
  sigil scan [path] [flags]

flags:
  --json FILE     write JSON report to file
  --md FILE       write markdown report to file
  --exit-code     exit non-zero if critical findings found
  --fix           interactive review and remediation (launches TUI)
  -h, --help      show this help

examples:
  sigil scan .                      scan current directory
  sigil scan src/ --exit-code       fail CI on critical secrets
  sigil scan . --fix                interactive remediation
  sigil scan . --json report.json   write machine-readable report
```

- Handle `-h` / `--help` explicitly: when the flag set's parse encounters them,
  print the custom usage and exit 0 (not exit 2).

**Acceptance criteria:**
- [ ] `sigil scan --help` exits 0 and prints a help block containing "examples:"
- [ ] `sigil scan -h` behaves identically
- [ ] `sigil scan --help` output does NOT contain Go's default "Usage of scan:"
- [ ] `sigil scan badflag` still exits non-zero with an error
- [ ] `go test ./...` still passes

**Tests:** Add `main_test.go` testing that `scanCmd` with `["--help"]` does not call
`os.Exit(1)`. Since `scanCmd` currently calls `fs.Parse` which triggers usage on
`ContinueOnError`, refactor to return early on help.

---

### T1.2 · `sigil hook --help`

**Problem:** `sigil hook --help` fails with "unknown hook command: --help" and exit 1.

**Files to touch:**
- Modify: `main.go` — `hookCmd()` function (lines 146-166)

**Approach:**
- In `hookCmd`, check for `--help` / `-h` / `help` before the subcommand switch.
- Print hook-specific help:

```
sigil hook — manage the git pre-commit hook

usage:
  sigil hook install     install pre-commit hook to .git/hooks/
  sigil hook uninstall   remove the pre-commit hook

the hook runs `sigil scan . --exit-code` and blocks commits with
critical-severity secrets. high and below warn but pass.
```

**Acceptance criteria:**
- [ ] `sigil hook --help` exits 0 and prints "install" and "uninstall"
- [ ] `sigil hook help` behaves identically
- [ ] `sigil hook install` still works (when in a git repo)
- [ ] `go test ./...` still passes

**Tests:** None needed (output verification is mechanical). Optionally add
`main_test.go` with a test that captures stdout for `hookCmd(["--help"])`.

---

### T1.3 · Improve root `sigil --help`

**Problem:** The root help is functional but flat. No examples, no "getting started"
hint, no mention of what happens with bare `sigil`.

**Files to touch:**
- Modify: `main.go` — `usage` constant (lines 18-30)

**Approach:**
- Restructure the `usage` const with sections:

```
sigil — find secrets. store them safely. never commit them again.

getting started:
  sigil                  launch the interactive TUI (scans current dir)
  sigil scan .           scan and print findings to terminal

commands:
  sigil scan [path] [flags]     scan a directory for secrets
  sigil hook <install|uninstall>  manage the git pre-commit hook
  sigil --version               print version
  sigil --help                  show this help

scan flags:
  --json FILE     write JSON report to file
  --md FILE       write markdown report to file
  --exit-code     exit non-zero if critical findings found
  --fix           interactive review and remediation (TUI)

learn more:
  secrets are stored in locket (github.com/tinkthemaker/locket).
  configure ignores via .sigil.yaml in your project root.
```

- Update the "unknown command" error message to suggest `sigil --help`.

**Acceptance criteria:**
- [ ] `sigil --help` output contains "getting started:" and "scan flags:"
- [ ] `sigil --help` output mentions `.sigil.yaml`
- [ ] `sigil badcommand` prints error + usage, exits 1
- [ ] `go test ./...` still passes

---

### T1.4 · Exit code semantics

**Problem:** Both scan errors and critical findings exit 1. A CI script can't
distinguish "sigil crashed" from "sigil found secrets." Standard convention:
0 = clean, 1 = findings found (when `--exit-code`), 2 = operational error.

**Files to touch:**
- Modify: `main.go` — `scanCmd()` error paths (lines 94-96, 106-107, 111-112)

**Approach:**
- Scan errors (directory not found, permission denied) → `os.Exit(2)`
- Report write errors → `os.Exit(2)`
- `--exit-code` with critical findings → `os.Exit(1)` (unchanged)
- No findings or non-critical → exit 0 (unchanged)
- Document in `--help`: "exit codes: 0 clean, 1 critical findings, 2 error"

**Acceptance criteria:**
- [ ] `sigil scan /nonexistent` exits 2
- [ ] `sigil scan . --exit-code` with critical findings exits 1
- [ ] `sigil scan . --exit-code` with no findings exits 0
- [ ] `sigil scan . --json /readonly/path` exits 2
- [ ] `go test ./...` still passes

---

## Tier 2 — Pattern Accuracy (fixes false positives)

### T2.1 · Tighten the AWS Secret Access Key pattern

**Problem:** The current pattern matches any 40-char base64 string near the word "aws":

```go
(?i)aws[\w.-]{0,20}\s*[:=]\s*["']?[A-Za-z0-9/+=]{40}["']?
```

The `[\w.-]{0,20}` gap is far too permissive. It matches `aws_region`,
`aws_config_file`, `aws_endpoint`, `aws_session_token`, or even `laws` inside a
comment — as long as a 40-char base64-looking value follows within 20 characters.
Base64-like 40-char strings are extremely common (SHA1 hashes, HMAC signatures,
encoded blobs, JWT segments, etc.), so this pattern produces false positives on
nearly any codebase that uses AWS at all.

**Files to touch:**
- Modify: `scan/patterns.go` — AWS Secret Access Key pattern (lines 22-29)

**Approach:**

Require explicit AWS canonical key names instead of a fuzzy proximity match:

```go
{
    Name: "AWS Secret Access Key",
    Regex: regexp.MustCompile(
        `(?i)(aws_secret_access_key|aws_secret_key|secret_access_key)\s*[:=]\s*["']?([A-Za-z0-9/+=]{40})["']?`,
    ),
    Severity:   SeverityCritical,
    Confidence: 85,
},
```

**Why these key names:** These are the exact environment variable / config keys the
AWS SDK and all major tooling use. Real AWS secrets in code are almost always
assigned to one of these names. Dropping the generic `secret_key` (without `aws_`
prefix) avoids overlap with the existing Generic Secret pattern.

**What about secrets assigned to non-standard names?** Those are caught by the
Generic Secret pattern (`secret|password|...` + value). The AWS Secret pattern
should be high-precision, not high-recall — the AGENTS.md says "no false mystery."

**Confidence bump justification:** 70 → 85. With exact key name matching, false
positive rate drops dramatically. The remaining risk is a test fixture with a
realistic key name, but test files are already skipped.

**Files to touch (tests):**
- Modify: `scan/scanner_test.go` — add regression test

**Acceptance criteria:**
- [ ] A file with `aws_secret_access_key = "ABCD...40chars..."` is detected
- [ ] A file with `aws_secret_access_key: ABCD...40chars...` (YAML, no quotes) is detected
- [ ] A file with `aws_region = "us-east-1"` is NOT flagged as AWS Secret
- [ ] A file with `aws_config_file = /path/to/credentials` is NOT flagged
- [ ] A file with a 40-char SHA1 hash and no AWS key name is NOT flagged
- [ ] `go test ./...` passes including new regression tests
- [ ] Confidence is 85

**Tests to add:**

```go
func TestPattern_AWSSecret_TightMatch(t *testing.T) {
    // Real secret with canonical key name → detected
    // aws_region with 40-char value → not detected
    // SHA1 hash with aws comment nearby → not detected
    // Export AWS_SECRET_ACCESS_KEY=... → detected
}
```

---

### T2.2 · Audit remaining patterns for over/under-matching

**Problem:** While the AWS pattern is the known offender, a systematic audit of all
10 patterns may reveal similar issues.

**Files to touch:**
- Potentially: `scan/patterns.go` — any pattern found to be too loose
- Modify: `scan/scanner_test.go` — add targeted tests for each pattern

**Approach:**

Review each pattern against these criteria:
1. **OpenAI `sk-[A-Za-z0-9]{20,}`**: The `{20,}` is unbounded — matches any 20+ char
   alphanumeric after `sk-`. This is correct for OpenAI's format but could match
   `sk-` prefixes in other contexts (Stripe uses `sk_` with underscore, so no overlap).
   Acceptable. Consider tightening to `{20,48}` if OpenAI never exceeds 48.

2. **Generic API Key**: `(?i)(api[_-]?key|apikey)\s*[:=]\s*["']?([A-Za-z0-9_\-]{16,})["']?`
   — the `{16,}` minimum is reasonable. The `_\-` character class is narrow enough.
   Review whether real API keys with dots, slashes, or plus signs are missed.

3. **Generic Secret**: `(?i)(secret|password|passwd|pwd)\s*[:=]...` — matches
   `secret_key = "value"` which now overlaps with the tightened AWS pattern. This is
   fine (belt and suspenders), but verify the test fixtures do not double-report.

4. **Slack Token**: `xox[baprs]-...` — the `[baprs]` allows `xoxs-` and `xoxr-` which
   are valid. Verify against real Slack token formats.

5. **Bearer Token**: `bearer\s+([A-Za-z0-9_\-\.]{20,})` — captures JWTs well.
   Consider whether the captured group is used correctly in the Finding (currently
   the full match is stored, not just the capture group).

**Acceptance criteria:**
- [ ] Each pattern has at least one positive and one negative test case
- [ ] No pattern matches common false positive strings (UUIDs, hashes, file paths)
- [ ] Document findings in a comment block above each pattern explaining the trade-off
- [ ] `go test ./...` passes

---

## Tier 3 — Core Features (new capability)

### T3.1 · Nested `.gitignore` support

**Problem:** The scanner reads only the root `.gitignore`. Git also reads
`.gitignore` files in subdirectories — these apply to files within that directory
and below. A repo with `frontend/.gitignore` (ignoring `node_modules/`, `dist/`) will
have those files scanned by Sigil even though Git ignores them.

**Files to touch:**
- Modify: `scan/gitignore.go` — add `ignoreStack` type
- Modify: `scan/scanner.go` — `Scan()` method, integrate nested loading
- Modify: `scan/gitignore_test.go` — add nested-scenario tests

**Approach:**

1. Add an `ignoreStack` type that holds multiple `ignoreList` layers, each scoped
   to a directory prefix:

```go
type ignoreLayer struct {
    dir  string       // relative dir (slash-separated), "" for root
    list *ignoreList
}

type ignoreStack struct {
    layers []ignoreLayer
}
```

2. `ignoreStack.Ignored(rel, isDir)` iterates all layers. For each layer whose `dir`
   is an ancestor of `rel`, strip the layer's prefix from `rel` and check the layer's
   rules. Last matching rule wins across all layers (mirroring git's precedence:
   deeper .gitignore files override shallower ones).

3. In `Scan()`, load the root `.gitignore` into the stack before walking. During the
   walk, when entering a directory, check for `.gitignore` in that directory and push
   a new layer. The walk callback receives directory paths in parent-before-child
   order, so layers are always available before they are needed.

4. Also load `.git/info/exclude` as a root-level layer (git's repo-local excludes).

**Precedence rules (matching git):**
- Patterns in a deeper `.gitignore` override patterns in a shallower one.
- Negation (`!`) in a deeper file un-ignores what a shallower file excluded.
- The last matching rule (in traversal order: root → deepest) wins.

**Acceptance criteria:**
- [ ] A secret in `frontend/node_modules/config.js` where `frontend/.gitignore`
      contains `node_modules/` is NOT reported
- [ ] A secret in `src/secrets.go` where root `.gitignore` contains `*.go` is
      NOT reported (existing behavior preserved)
- [ ] `.git/info/exclude` patterns are respected
- [ ] Negation in a nested `.gitignore` correctly un-ignores
- [ ] Existing gitignore tests still pass unchanged
- [ ] `go test ./...` passes

**Tests to add:**

```go
func TestScanner_NestedGitignore(t *testing.T) {
    // Create tmp/.gitignore (root), tmp/sub/.gitignore (nested)
    // Verify nested rules apply to files under sub/
}

func TestScanner_GitInfoExclude(t *testing.T) {
    // Create tmp/.git/info/exclude with a pattern
    // Verify it is respected
}
```

---

### T3.2 · `.sigil.yaml` config file for path exclusions

**Problem:** Users have no way to exclude paths beyond `.gitignore` and the hardcoded
skip list. Some paths are not gitignored (they are tracked in the repo) but should not
be scanned for secrets — generated code, vendored SDKs, fixture data, etc.

**Files to touch:**
- Create: `scan/config.go` — config struct, loader, YAML parsing
- Create: `scan/config_test.go` — config loading tests
- Modify: `scan/scanner.go` — `Scanner` struct gains a `Config` field; `Scan()` merges
  config ignores with `.gitignore` ignores
- Modify: `main.go` — load config before scanning, pass to scanner
- Modify: `go.mod` — add `gopkg.in/yaml.v3`
- Modify: `README.md` — document `.sigil.yaml`

**Config schema (v0.1 — ignores only):**

```yaml
# .sigil.yaml — sigil configuration
# Place in your project root (or any parent of the scan target).

ignore:
  # Additional paths to exclude from scanning.
  # Uses .gitignore glob syntax: *, **, /, ! patterns.
  - "vendor/"
  - "*.generated.go"
  - "**/fixtures/**"
  - "migrations/*.sql"
```

**Loader behaviour:**

1. Search strategy: starting from the scan root, walk up directory by directory.
   Stop when `.sigil.yaml` is found, or when a `.git` directory is encountered
   (repo root), or when the filesystem root is hit. This mirrors how prettier,
   eslint, and similar tools discover config.
2. If no `.sigil.yaml` is found, scan proceeds with defaults (no config-driven ignores).
3. Config ignore patterns are parsed using the same `ignoreRule` parser as `.gitignore`
   (reuse existing code in `scan/gitignore.go`). They are merged into the ignore stack
   as a root-level layer alongside `.gitignore` and `.git/info/exclude`.
4. Malformed YAML is a hard error (exit 2), not silently ignored. Print the parse error
   with the file path and line number.
5. Unknown top-level keys are a warning, not an error (forward compatibility).

**Scanner integration:**

```go
type Scanner struct {
    Patterns []Pattern
    Config   *Config  // nil = no config (use defaults)
}
```

The `Config` field holds the parsed `.sigil.yaml`. In `Scan()`, the config's ignore
patterns are added to the ignore stack as a root-level layer.

**New dependency:** `gopkg.in/yaml.v3` — the standard Go YAML library. Single import,
well-maintained, MIT-licensed. Does not conflict with AGENTS.md §9 "No external
scanning libraries" (this is config parsing, not scanning).

**Files to touch (tests):**
- Create: `scan/config_test.go`

**Acceptance criteria:**
- [ ] A `.sigil.yaml` with `ignore: ["vendor/"]` causes `vendor/foo.go` to be skipped
- [ ] A `.sigil.yaml` with `ignore: ["*.generated.go"]` causes `api.generated.go` skipped
- [ ] Config ignore + `.gitignore` work together (both respected)
- [ ] No `.sigil.yaml` → scan works identically to today (no regression)
- [ ] Malformed YAML → exit 2 with clear error message
- [ ] Config found by walking up from scan root (e.g., `sigil scan src/` finds root config)
- [ ] `go test ./...` passes

**Tests to add:**

```go
func TestConfig_LoadValid(t *testing.T) { /* parse ignore list */ }
func TestConfig_LoadMalformed(t *testing.T) { /* returns error */ }
func TestConfig_NoFile(t *testing.T) { /* returns nil config, no error */ }
func TestConfig_Discovery_WalkUp(t *testing.T) { /* finds parent .sigil.yaml */ }
func TestScanner_ConfigIgnores(t *testing.T) { /* scanner skips config-ignored paths */ }
```

---

### T3.3 · `--config` flag

**Problem:** Users cannot override the config file location. CI may want to use a
different config than local dev, or test a config change without editing the
committed file.

**Files to touch:**
- Modify: `main.go` — `scanCmd()` add `--config FILE` flag

**Approach:**
- Add `configPath := fs.String("config", "", "path to .sigil.yaml (overrides auto-discovery)")`
- If `--config` is provided, load from that path instead of auto-discovery.
- If the specified path does not exist, exit 2 with a clear error.
- Default (no flag): auto-discovery as described in T3.2.

**Acceptance criteria:**
- [ ] `sigil scan . --config ci-sigil.yaml` uses the specified config
- [ ] `sigil scan . --config /nonexistent` exits 2 with "config file not found"
- [ ] `sigil scan .` (no flag) still auto-discovers `.sigil.yaml`
- [ ] `go test ./...` passes

---

## Tier 4 — Ease of Use (UX improvements)

These items address the core question: **can someone pick this up and run it without
extra configuration?** Ranked by impact on a first-time user.

### T4.1 · `--json` stdout output (pipe-friendly)

**Problem:** `--json` requires a file path. A user who wants `sigil scan . --json | jq`
cannot — they must write to a file first. This is a significant friction point for CI
scripting and ad-hoc analysis.

**Files to touch:**
- Modify: `main.go` — `scanCmd()` flag handling
- Modify: `report/json.go` — add `WriteJSONWriter(w io.Writer, ...)` variant

**Approach:**

Option A (recommended): introduce a `--format` flag that replaces `--json`/`--md`
for new use cases while keeping the old flags for backward compat:

```
--format text     default: human-readable findings (current behavior)
--format json     JSON to stdout
--format md       markdown to stdout
--out FILE        write to file instead of stdout (works with --format)
```

Option B (minimal change): keep `--json FILE` and add `--stdout`:

```
--json FILE       write JSON to file (unchanged)
--stdout          print findings as JSON to stdout (no file needed)
```

Option C (custom flag.Value): make `--json` accept an optional value:

```
sigil scan . --json              → JSON to stdout
sigil scan . --json report.json  → JSON to file
```

This is the best UX but requires a custom `flag.Value` implementation since Go's
`flag` package does not support optional-value flags.

**Recommendation:** Option C for the best UX. The custom `flag.Value` is ~20 lines.
Fall back to Option A if the team prefers explicit flags.

**Acceptance criteria:**
- [ ] `sigil scan . --json` outputs JSON to stdout
- [ ] `sigil scan . --json report.json` writes JSON to file (unchanged)
- [ ] `sigil scan . --json | jq '.summary.critical'` works in a pipeline
- [ ] JSON output to stdout is masked (no raw secrets in the pipe)
- [ ] `go test ./...` passes

---

### T4.2 · Colored CLI output

**Problem:** The CLI scan output is plain text. Severity-colored output would help
readability in terminal. The color palette already exists in `tui/styles.go` — it can
be shared.

**Files to touch:**
- Modify: `main.go` — `printSummary()` and finding output loop (lines 99-143)
- Create: `cli/styles.go` (or add to `main.go`) — CLI-specific styling using lipgloss

**Approach:**
- Colour the severity tag in each finding line: `[critical]` in red, `[high]` in amber,
  `[medium]` in green, `[low]` in blue. Reuse the `tui/styles.go` palette.
- Colour the summary line: the `◆` accent, the critical count in red, etc.
- Detect whether stdout is a terminal (`term.IsTerminal`). If piped or redirected,
  output plain text (no ANSI codes). This is critical for CI logs and file redirects.
- Respect `NO_COLOR` environment variable (https://no-color.org/).

**Acceptance criteria:**
- [ ] `sigil scan .` in a terminal shows colored severity tags
- [ ] `sigil scan . | cat` outputs plain text (no ANSI codes)
- [ ] `NO_COLOR=1 sigil scan .` outputs plain text
- [ ] `go test ./...` passes

---

### T4.3 · Upgrade TUI text inputs to `bubbles/textinput`

**Problem:** The TUI's path input (ScanScreen) and name input (RemediateScreen) are
character-by-character: no paste, no cursor movement (left/right arrows), no
Home/End, no Ctrl+A/Ctrl+E, no word deletion (Ctrl+W). Every character is appended
to the end; backspace removes the last character. This is a major friction point for
anyone typing a path longer than a few characters.

**Files to touch:**
- Modify: `tui/tui.go` — `Model` struct gains `textinput.Model` fields
- Modify: `tui/tui.go` — `handleScanKey()`, `handleRemediateKey()` delegate to textinput
- Modify: `tui/screens.go` — render textinput views instead of manual string building
- Modify: `go.mod` — add `charm.land/bubbles/v2`

**Approach:**
- Add `pathInput textinput.Model` and `nameInput textinput.Model` to the `Model` struct.
- Initialize in `Run()`: `textinput.New()` with appropriate placeholders and CharLimit.
- In `handleScanKey`/`handleRemediateKey`, call `m.pathInput.Update(msg)` /
  `m.nameInput.Update(msg)` for key events. The textinput component handles cursor
  movement, paste, word deletion, etc.
- In `scanView()`/`remediateView()`, render `m.pathInput.View()` instead of the
  manual `"path → " + m.path` string.
- The `enter` key still triggers scan/remediate. Extract the value via `m.pathInput.Value()`.

**Backward compat:** The existing `handleScanKey` and `handleRemediateKey` logic for
`enter`, `esc`, `tab` stays. Only the character-typing and `backspace` handling is
replaced by textinput delegation.

**Acceptance criteria:**
- [ ] Left/right arrow keys move the cursor within the input
- [ ] Ctrl+A / Home moves to start; Ctrl+E / End moves to end
- [ ] Ctrl+W deletes the previous word
- [ ] Paste (Ctrl+V or terminal paste) inserts text at cursor
- [ ] The scan still triggers on Enter with the input's current value
- [ ] The remediation name suggestion still pre-fills correctly
- [ ] `go test ./...` passes (update `testModel()` to use textinput)

---

### T4.4 · Locket onboarding guidance

**Problem:** A first-time user who scans, finds a secret, and hits `r` to remediate
gets "locket not found in PATH" with no explanation of what locket is or how to get
it. The manual command is shown but the context is missing.

**Files to touch:**
- Modify: `tui/screens.go` — `remediateView()` manual-command section (lines 177-184)
- Modify: `README.md` — add a clearer locket section

**Approach:**
- When locket is not found, show a two-line guidance block before the manual command:

```
locket (your encrypted vault) is not installed.

install:  go install github.com/tinkthemaker/locket@latest
learn:    github.com/tinkthemaker/locket

or run this command yourself, then mark the finding as handled:

  printf %s 'your-secret' | locket add 'CONFIG_AWS_SECRET' --stdin

m mark as handled · esc back
```

- The manual command path (lines 177-184) already shows the command. Add the
  guidance block above it.
- Update the Summary screen: if locket was not available for any remediation, show
  a hint: "install locket to automate remediation: github.com/tinkthemaker/locket"

**Acceptance criteria:**
- [ ] Remediate screen with no locket shows install instructions
- [ ] The URL is correct and clickable in terminals that support it
- [ ] The manual command is still shown below the guidance
- [ ] Summary screen shows locket hint if any remediation was manual
- [ ] `go test ./...` passes (update view test to check for "install" text)

---

### T4.5 · Remove blanket `.md` skip

**Problem:** `shouldSkipFile` skips ALL `.md` files. This means a secret in a README,
CONTRIBUTING guide, or inline documentation is missed. The `.example` suffix and
test-directory skip are sufficient to avoid fixture false positives.

**Files to touch:**
- Modify: `scan/scanner.go` — `shouldSkipFile()` (line 80)

**Approach:**
- Remove the `strings.HasSuffix(base, ".md")` condition from `shouldSkipFile`.
- Keep `.example` skip (documentation with example credentials).
- Keep `test/` directory skip.
- Keep `.test.` file skip.

**Risk:** Markdown files with example API keys (like this README) will now be scanned.
The README contains `AKIAIO...MPLE` which is intentionally not a real key. Verify the
scanner does not false-positive on the ellipsis-formatted example. (The AWS Access Key
pattern `AKIA[0-9A-Z]{16}` requires exactly 20 chars; `AKIAIO...MPLE` is 14 chars and
contains dots, so it will NOT match. Verified.)

**Acceptance criteria:**
- [ ] A secret in `README.md` is detected
- [ ] A secret in `docs/guide.md` is detected
- [ ] Existing test fixtures still pass (no new false positives)
- [ ] The README's example `AKIAIO...MPLE` is NOT flagged (too short, contains dots)
- [ ] `go test ./...` passes

---

## Tier 5 — `scan --fix` Enhancement

### T5.1 · Note: `--fix` is already wired

**Current state:** `sigil scan . --fix` already launches the TUI with the correct path
and version. The TUI scans, presents findings in ReviewScreen, and the remediation flow
stores secrets in locket. This connection exists in `main.go` lines 80-90 and works.

**What is NOT done:** After storing a secret in locket, the source file still contains
the hardcoded value. The user must manually edit the file to replace the secret with
a reference (e.g., `os.Getenv("CONFIG_AWS_SECRET")`). The TUI does not offer to do
this, and AGENTS.md §11 says "Never modify files without explicit user confirmation."

**Enhancement options (pick based on appetite):**

**Option A — "Next steps" guidance (low effort, high value):**
After successful locket storage, show a toast or panel:

```
◆ stored in locket as CONFIG_AWS_SECRET_KEY

next: replace the hardcoded value in config.py:3 with an environment
lookup. for python: os.environ["CONFIG_AWS_SECRET_KEY"]
```

This does not modify files. It guides the user. Language detection is a simple
file-extension lookup (`.py` → python, `.js`/`.ts` → node, `.go` → go, `.env` →
shell export).

**Option B — Interactive file replacement (higher effort, needs AGENTS.md exception):**
After locket storage, offer to replace the secret in the source file with a reference.
Show a diff preview, require explicit `y` confirmation. This crosses the "never modify
files" rule, so it needs an AGENTS.md update: "Files may be modified during remediation
with explicit user confirmation per-finding."

**Recommendation:** Option A for this plan. Option B is a v0.3 feature that needs
specification.

**Files to touch (Option A):**
- Modify: `tui/tui.go` — `remediateDoneMsg` handler, add next-steps message
- Modify: `tui/screens.go` — `remediateView()` or a new toast
- Create: `tui/hint.go` — `replacementHint(finding) string` extension-based lookup

**Acceptance criteria (Option A):**
- [ ] After locket storage, a next-steps message appears with file location + language hint
- [ ] The hint matches the file extension (`.py` → `os.environ`, `.js` → `process.env`)
- [ ] Unknown extensions produce a generic hint ("replace the value with a reference to CONFIG_NAME")
- [ ] The message does not contain the raw secret
- [ ] `go test ./...` passes

---

## Recommended Execution Order

**PR 1 — Tier 1 (Help & Exit Codes):** All four items. Self-contained, no new deps,
no behavior changes beyond better output and exit codes. ~1-2 hours.

**PR 2 — Tier 2 (Pattern Accuracy):** AWS pattern fix + pattern audit. Self-contained.
Must include regression tests. ~1-2 hours.

**PR 3 — Tier 3 Part 1 (Nested .gitignore):** New `ignoreStack` type + scanner
integration. ~2-3 hours.

**PR 4 — Tier 3 Part 2 (.sigil.yaml):** New `scan/config.go`, YAML dependency, scanner
integration, `--config` flag. Largest PR. ~3-4 hours.

**PR 5 — Tier 4 (Ease of Use):** Pick the items with highest impact:
- T4.1 (`--json` stdout) — highest value for CI users
- T4.3 (textinput upgrade) — highest value for TUI users
- T4.4 (locket onboarding) — highest value for first-time users
- T4.2 (colored CLI) — quick win
- T4.5 (.md skip removal) — quick win, do with T2 pattern tests

T4.3 and T4.4 can be done in parallel since they touch different parts of the TUI.

**PR 6 — Tier 5 (Next-steps guidance):** Small TUI enhancement. ~1 hour.

---

## Verification Checklist (run after every PR)

```bash
go build ./...                           # compiles
go vet ./...                             # no vet issues
go test ./...                            # all tests pass
go test -race ./...                      # no data races (TUI goroutines)
sigil --help                             # root help renders
sigil scan --help                        # scan help renders (not Go default)
sigil hook --help                        # hook help renders
sigil scan .                             # finds secrets, prints summary
sigil scan . --json                      # JSON to stdout (after T4.1)
sigil scan . --json report.json          # JSON to file
sigil scan . --fix                       # launches TUI (interactive terminal)
sigil scan /nonexistent                  # exits 2 (after T1.4)
sigil scan . --exit-code                 # exits 1 if critical findings
```

---

## What This Plan Does NOT Include (explicit non-goals)

- **Custom regex patterns via config.** The `.sigil.yaml` is for ignores only.
  Custom detection patterns require a specification for regex authoring, testing,
  and conflict resolution. Defer to v0.2+.
- **Entropy-based detection.** AGENTS.md §2 explicitly excludes this. Regex-only.
- **Git history scanning.** Working tree only. Git history scanning is a separate
  tool or a v0.3 feature.
- **Cloud provider secret management (IAM, Azure KV).** AGENTS.md §2 excludes.
  Pattern tightening (Tier 2) improves detection of existing patterns; it does not
  add cloud-provider-specific scanning.
- **Global user config (`~/.sigil/config.yaml`).** Project-level `.sigil.yaml` only.
  Global config is v0.2.
- **Windows cross-platform pre-commit hook.** The current POSIX sh hook works with
  Git Bash on Windows. A native Windows hook needs a PowerShell or batch variant and
  is low-priority (most Windows devs use Git Bash).
- **Automatic file modification / secret replacement.** AGENTS.md §11: "Never modify
  files without explicit user confirmation." Tier 5 Option A (guidance) does not
  modify files. Option B (actual replacement) is deferred.
- **Web dashboard, VS Code extension, GitHub Action.** All in AGENTS.md §13 non-goals.
- **Progress bar for CLI scans.** The TUI has a spinner; CLI scan is fast enough for
  most repos. Defer unless large-repo performance becomes an issue.

---

## Notes for the Implementer

- **Charm v2 import paths:** Use `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`,
  `charm.land/bubbles/v2` — NOT `github.com/charmbracelet/...`. The go.mod already uses
  the correct paths for bubbletea and lipgloss. Adding bubbles requires
  `go get charm.land/bubbles/v2`.
- **AGENTS.md updates:** Tier 1 can proceed without AGENTS.md changes (help and exit
  codes don't conflict). Tier 2 (pattern fix) is within scope. Tier 3 (.sigil.yaml)
  and Tier 4 (CLI flags) cross the scope lock — update AGENTS.md §2, §4, §13 before
  starting those tiers.
- **YAML dependency:** `gopkg.in/yaml.v3` is the standard. Run `go get gopkg.in/yaml.v3`
  and `go mod tidy` after adding the import.
- **Test fixtures:** Never use real secrets. The existing tests use `AKIAIO...MPLE`
  (with literal dots) which does not match the real AWS pattern (requires `[0-9A-Z]{16}`
  after `AKIA`). New tests should follow the same convention: realistic format,
  obviously-fake values.
- **Line budget:** AGENTS.md says "Max 2,000 lines including tests." Current is ~1,800.
  Tier 3 (config + nested gitignore) adds the most code. Monitor the count; if it
  exceeds 2,200, consider raising the budget in AGENTS.md or deferring lower-priority
  items.
