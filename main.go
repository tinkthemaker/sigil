package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/charmbracelet/x/term"

	"github.com/tinkthemaker/sigil/hook"
	"github.com/tinkthemaker/sigil/report"
	"github.com/tinkthemaker/sigil/scan"
	"github.com/tinkthemaker/sigil/tui"
)

const version = "0.1.0"

const usage = `sigil — find secrets. store them safely. never commit them again.

usage:
  sigil                          launch the interactive TUI (scans current dir)
  sigil scan [path]              scan directory, print findings
  sigil scan [path] --json FILE  write JSON report
  sigil scan [path] --md FILE    write markdown report
  sigil scan [path] --exit-code  exit non-zero on critical findings
  sigil scan [path] --fix        interactive review and remediation (TUI)
  sigil hook install             install git pre-commit hook
  sigil hook uninstall           remove git pre-commit hook
  sigil --version
  sigil --help`

func main() {
	// no arguments (including double-click on Windows): launch the TUI
	if len(os.Args) < 2 {
		if !interactive() {
			// piped or redirected (CI, `sigil | less`): the TUI would hang
			// headless, so print usage instead
			fmt.Println(usage)
			return
		}
		if err := tui.Run(".", version); err != nil {
			fmt.Fprintf(os.Stderr, "tui error: %v\n", err)
			os.Exit(1)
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
		fmt.Println(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n%s\n", os.Args[1], usage)
		os.Exit(1)
	}
}

func scanCmd(args []string) {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	jsonOut := fs.String("json", "", "write JSON report to file")
	mdOut := fs.String("md", "", "write Markdown report to file")
	exitCode := fs.Bool("exit-code", false, "exit non-zero if critical findings found")
	fix := fs.Bool("fix", false, "interactive review and remediation")
	fs.Parse(args)

	// Go's flag parsing stops at the first positional argument, so
	// "sigil scan . --exit-code" would silently drop the flag. Re-parse
	// anything after the path.
	path := "."
	if fs.NArg() > 0 {
		path = fs.Arg(0)
		fs.Parse(fs.Args()[1:])
	}

	if *fix {
		if !interactive() {
			fmt.Fprintln(os.Stderr, "scan --fix requires an interactive terminal")
			os.Exit(1)
		}
		if err := tui.Run(path, version); err != nil {
			fmt.Fprintf(os.Stderr, "tui error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	scanner := scan.NewScanner()
	findings, err := scanner.Scan(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
		os.Exit(1)
	}

	for _, f := range findings {
		fmt.Println(f.String())
	}
	printSummary(findings)

	if *jsonOut != "" {
		if err := report.WriteJSON(*jsonOut, findings, path); err != nil {
			fmt.Fprintf(os.Stderr, "json report error: %v\n", err)
		}
	}
	if *mdOut != "" {
		if err := report.WriteMarkdown(*mdOut, findings, path); err != nil {
			fmt.Fprintf(os.Stderr, "markdown report error: %v\n", err)
		}
	}

	if *exitCode {
		for _, f := range findings {
			if f.Severity == scan.SeverityCritical {
				os.Exit(1)
			}
		}
	}
}

// interactive reports whether stdin and stdout are both attached to a
// terminal — Bubble Tea hangs silently when either is a pipe or file.
func interactive() bool {
	return term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
}

func printSummary(findings []scan.Finding) {
	if len(findings) == 0 {
		fmt.Println("◆ no secrets found")
		return
	}
	counts := map[scan.Severity]int{}
	for _, f := range findings {
		counts[f.Severity]++
	}
	fmt.Printf("◆ %d finding(s) · %d critical · %d high · %d medium · %d low\n",
		len(findings),
		counts[scan.SeverityCritical], counts[scan.SeverityHigh],
		counts[scan.SeverityMedium], counts[scan.SeverityLow])
	fmt.Println("→ run sigil scan with --fix to review and store secrets in locket")
}

func hookCmd(args []string) {
	if len(args) < 1 {
		fmt.Println("usage: sigil hook <install|uninstall>")
		os.Exit(1)
	}
	switch args[0] {
	case "install":
		if err := hook.Install(); err != nil {
			fmt.Fprintf(os.Stderr, "hook install error: %v\n", err)
			os.Exit(1)
		}
	case "uninstall":
		if err := hook.Uninstall(); err != nil {
			fmt.Fprintf(os.Stderr, "hook uninstall error: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown hook command: %s\n", args[0])
		os.Exit(1)
	}
}
