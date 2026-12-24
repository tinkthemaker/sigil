package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/charmbracelet/x/term"
	"github.com/tinkthemaker/sigil/hook"
	"github.com/tinkthemaker/sigil/report"
	"github.com/tinkthemaker/sigil/scan"
	"github.com/tinkthemaker/sigil/tui"
)

const version = "0.2.0"

// exit codes: 0 clean, 1 critical findings, 2 operational error
const (
	exitClean    = 0
	exitFindings = 1
	exitError    = 2
)

const rootUsage = `sigil — find secrets. store them safely. never commit them again.

getting started:
  sigil                  launch the interactive TUI (scans current dir)
  sigil scan .           scan and print findings to terminal

commands:
  sigil scan [path] [flags]        scan a directory for secrets
  sigil hook <install|uninstall>   manage the git pre-commit hook
  sigil --version                  print version
  sigil --help                     show this help

scan flags:
  --json FILE     write JSON report to file (use '-' for stdout)
  --md FILE       write markdown report to file (use '-' for stdout)
  --exit-code     exit non-zero if critical findings found
  --fix           interactive review and remediation (TUI)
  --config FILE   path to .sigil.yaml (overrides auto-discovery)

learn more:
  secrets are stored in locket (github.com/tinkthemaker/locket).
  configure ignores via .sigil.yaml in your project root.

exit codes:
  0   no critical findings
  1   critical findings found (with --exit-code)
  2   operational error
`

const scanUsage = `sigil scan — scan a directory for secrets

usage:
  sigil scan [path] [flags]

flags:
  --json FILE     write JSON report to file (use '-' for stdout)
  --md FILE       write markdown report to file (use '-' for stdout)
  --exit-code     exit non-zero if critical findings found
  --fix           interactive review and remediation (launches TUI)
  --config FILE   path to .sigil.yaml (overrides auto-discovery)
  -h, --help      show this help

examples:
  sigil scan .                       scan current directory
  sigil scan src/ --exit-code        fail CI on critical secrets
  sigil scan . --fix                 interactive remediation
  sigil scan . --json -              JSON to stdout (pipe to jq)
  sigil scan . --json report.json    JSON report to file

exit codes:
  0   no critical findings
  1   critical findings found (with --exit-code)
  2   operational error
`

const hookUsage = `sigil hook — manage the git pre-commit hook

usage:
  sigil hook install     install pre-commit hook to .git/hooks/
  sigil hook uninstall   remove the pre-commit hook

the hook runs "sigil scan . --exit-code" and blocks commits with
critical-severity secrets. high and below warn but pass.
`

func main() {
	// no arguments (including double-click on Windows): launch the TUI
	if len(os.Args) < 2 {
		if !interactive() {
			// piped or redirected (CI, `sigil | less`): the TUI would hang
			// headless, so print usage instead
			fmt.Print(rootUsage)
			return
		}
		if err := tui.Run(".", version); err != nil {
			fmt.Fprintf(os.Stderr, "tui error: %v\n", err)
			os.Exit(exitError)
		}
		return
	}

	switch os.Args[1] {
	case "scan":
		scanCmd(os.Args[2:])
	case "hook":
		hookCmd(os.Args[2:])
	case "--version", "-v", "version":
		fmt.Println("sigil " + version)
	case "--help", "-h", "help":
		fmt.Print(rootUsage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n%s\n", os.Args[1], rootUsage)
		os.Exit(exitError)
	}
}

func scanCmd(args []string) {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // suppress default error output; we handle it ourselves
	jsonOut := fs.String("json", "", "write JSON report to file (use '-' for stdout)")
	mdOut := fs.String("md", "", "write Markdown report to file (use '-' for stdout)")
	exitCode := fs.Bool("exit-code", false, "exit non-zero if critical findings found")
	fix := fs.Bool("fix", false, "interactive review and remediation")
	configPath := fs.String("config", "", "path to .sigil.yaml (overrides auto-discovery)")

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fmt.Print(scanUsage)
			return
		}
		fmt.Fprintf(os.Stderr, "%s\n\n%s", err.Error(), scanUsage)
		os.Exit(exitError)
	}

	// Handle -h / --help explicitly (flag.ContinueOnError sets ErrHelp)
	for _, a := range args {
		if a == "-h" || a == "--help" {
			fmt.Print(scanUsage)
			return
		}
	}

	path := "."
	if fs.NArg() > 0 {
		path = fs.Arg(0)
		// Go's flag parsing stops at the first positional argument, so
		// "sigil scan . --json file" would silently drop the flag. Re-parse
		// anything after the path.
		fs.Parse(fs.Args()[1:])
	}

	if *fix {
		if !interactive() {
			fmt.Fprintln(os.Stderr, "scan --fix requires an interactive terminal")
			os.Exit(exitError)
		}
		if err := tui.Run(path, version); err != nil {
			fmt.Fprintf(os.Stderr, "tui error: %v\n", err)
			os.Exit(exitError)
		}
		return
	}

	scanner := scan.NewScanner()
	if *configPath != "" {
		cfg, err := scan.LoadConfigFile(*configPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "config error: %v\n", err)
			os.Exit(exitError)
		}
		scanner.Config = cfg
	} else {
		cfg, err := scan.DiscoverConfig(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "config error: %v\n", err)
			os.Exit(exitError)
		}
		scanner.Config = cfg
	}

	// Validate the scan path exists before scanning
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "scan error: %s is not a directory\n", path)
		os.Exit(exitError)
	}

	findings, err := scanner.Scan(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
		os.Exit(exitError)
	}

	// When writing JSON or markdown to stdout, suppress the text output
	// to avoid polluting the pipe.
	stdoutReport := (*jsonOut == "-" || *mdOut == "-")

	if !stdoutReport {
		for _, f := range findings {
			fmt.Println(f.String())
		}
		printSummary(findings)
	}

	if *jsonOut != "" {
		if err := writeReport(*jsonOut, func(w io.Writer) error {
			return report.WriteJSONWriter(w, findings, path)
		}); err != nil {
			fmt.Fprintf(os.Stderr, "json report error: %v\n", err)
			os.Exit(exitError)
		}
	}
	if *mdOut != "" {
		if err := writeReport(*mdOut, func(w io.Writer) error {
			return report.WriteMarkdownWriter(w, findings, path)
		}); err != nil {
			fmt.Fprintf(os.Stderr, "markdown report error: %v\n", err)
			os.Exit(exitError)
		}
	}

	if *exitCode {
		for _, f := range findings {
			if f.Severity == scan.SeverityCritical {
				os.Exit(exitFindings)
			}
		}
	}
}

// writeReport writes a report to a file or stdout (when dest is "-").
func writeReport(dest string, write func(io.Writer) error) error {
	if dest == "-" {
		return write(os.Stdout)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	return write(f)
}

// interactive reports whether stdin and stdout are both attached to a
// terminal — Bubble Tea hangs silently when either is a pipe or file.
func interactive() bool {
	return term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
}

// colorEnabled reports whether colored output should be used: only in a
// terminal and when NO_COLOR is unset (https://no-color.org/).
func colorEnabled() bool {
	return term.IsTerminal(os.Stdout.Fd()) && os.Getenv("NO_COLOR") == ""
}

func printSummary(findings []scan.Finding) {
	if len(findings) == 0 {
		fmt.Printf("%s no secrets found\n", accent("◆"))
		return
	}
	counts := map[scan.Severity]int{}
	for _, f := range findings {
		counts[f.Severity]++
	}
	fmt.Printf("◆ %d finding(s) · %s · %s · %s · %s\n",
		len(findings),
		severityCount(scan.SeverityCritical, counts[scan.SeverityCritical]),
		severityCount(scan.SeverityHigh, counts[scan.SeverityHigh]),
		severityCount(scan.SeverityMedium, counts[scan.SeverityMedium]),
		severityCount(scan.SeverityLow, counts[scan.SeverityLow]))
	fmt.Printf("%s run sigil scan with --fix to review and store secrets in locket\n", dim("→"))
}

func hookCmd(args []string) {
	if len(args) < 1 || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		fmt.Print(hookUsage)
		if len(args) < 1 {
			os.Exit(exitError)
		}
		return
	}
	switch args[0] {
	case "install":
		if err := hook.Install(); err != nil {
			fmt.Fprintf(os.Stderr, "hook install error: %v\n", err)
			os.Exit(exitError)
		}
	case "uninstall":
		if err := hook.Uninstall(); err != nil {
			fmt.Fprintf(os.Stderr, "hook uninstall error: %v\n", err)
			os.Exit(exitError)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown hook command: %s\n\n%s\n", args[0], hookUsage)
		os.Exit(exitError)
	}
}
