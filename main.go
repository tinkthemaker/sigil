package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/tinkthemaker/sigil/hook"
	"github.com/tinkthemaker/sigil/report"
	"github.com/tinkthemaker/sigil/scan"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: sigil <scan|hook>")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "scan":
		scanCmd(os.Args[2:])
	case "hook":
		hookCmd(os.Args[2:])
	default:
		fmt.Printf("unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}

func scanCmd(args []string) {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	jsonOut := fs.String("json", "", "write JSON report to file")
	mdOut := fs.String("md", "", "write Markdown report to file")
	exitCode := fs.Bool("exit-code", false, "exit non-zero if critical findings found")
	fs.Parse(args)

	path := "."
	if fs.NArg() > 0 {
		path = fs.Arg(0)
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
		fmt.Printf("unknown hook command: %s\n", args[0])
		os.Exit(1)
	}
}
