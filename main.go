package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	strict := false
	target := "."
	targetSet := false
	for _, arg := range args {
		switch {
		case arg == "--strict" || arg == "-strict":
			strict = true
		case strings.HasPrefix(arg, "-"):
			fmt.Fprintf(stderr, "modaudit: unknown flag %s\n", arg)
			fmt.Fprintln(stderr, "usage: modaudit [--strict] [path]")
			return 2
		default:
			if targetSet {
				fmt.Fprintln(stderr, "usage: modaudit [--strict] [path]")
				return 2
			}
			target = arg
			targetSet = true
		}
	}

	report, err := AuditPath(target)
	if err != nil {
		fmt.Fprintf(stderr, "modaudit: %v\n", err)
		return 2
	}
	for _, finding := range report.Findings {
		fmt.Fprintln(stdout, finding.String())
	}
	if report.OK() {
		fmt.Fprintf(stdout, "ok: %d go.mod file(s) audited\n", report.Files)
		return 0
	}
	if strict {
		return 1
	}
	return 0
}
