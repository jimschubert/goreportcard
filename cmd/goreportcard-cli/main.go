package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jimschubert/goreportcard/internal/check"
	"github.com/jimschubert/goreportcard/internal/version"
)

// dotPrintf fills in the blank space between two strings with dots. The total
// length displayed is indicated by fullLen. The left string is specified by
// lfStr. The right string is formatted. At least two dots are shown, even if
// this means the total length exceeds fullLen.
func dotPrintf(w io.Writer, fullLen int, lfStr, rtFmtStr string, args ...any) {
	rtStr := fmt.Sprintf(rtFmtStr, args...)
	dotLen := max(fullLen-len(lfStr)-len(rtStr), 2)
	fmt.Fprintf(w, "%s %s %s\n", lfStr, strings.Repeat(".", dotLen), rtStr)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the CLI and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("goreportcard-cli", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("d", ".", "Root directory of your Go application")
	verbose := fs.Bool("v", false, "Verbose output")
	threshold := fs.Float64("t", 0, "Threshold of failure command")
	jsonOutput := fs.Bool("j", false, "JSON output")
	noError := fs.Bool("no-error", false, "Always exit with code 0, even on fatal errors, checker errors, or a grade below the threshold. Errors are still reported")
	showVersion := fs.Bool("version", false, "Print version information")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, version.String())
		return 0
	}

	result, err := check.Run(*dir, true)
	if err != nil {
		fmt.Fprintf(stderr, "Fatal error checking %s: %s\n", *dir, err.Error())
		return exitCode(result, err, *threshold, *noError)
	}

	if *jsonOutput {
		marshalledResults, _ := json.Marshal(result)
		fmt.Fprintln(stdout, string(marshalledResults))
	} else {
		printText(stdout, result, *verbose)
	}

	if result.DidError {
		fmt.Fprintln(stderr, "One or more checks failed to run; the grade may be unreliable")
	}
	if result.Average*100 < *threshold {
		fmt.Fprintf(stderr, "Grade %.1f%% is below threshold %.1f%%\n", result.Average*100, *threshold)
	}
	return exitCode(result, nil, *threshold, *noError)
}

// exitCode decides the process exit code. It's non-zero when run fails, checker errors, or average < threshold.
// When noError is set, exit code is always 0 (original behavior of goreportcard-cli).
func exitCode(result check.ChecksResult, err error, threshold float64, noError bool) int {
	if noError {
		return 0
	}
	if err != nil || result.DidError || result.Average*100 < threshold {
		return 1
	}
	return 0
}

func printText(w io.Writer, result check.ChecksResult, verbose bool) {
	dotPrintf(w, 24, "Grade", "%s %.1f%%", result.Grade, result.Average*100)
	dotPrintf(w, 24, "Files", "%d", result.Files)
	dotPrintf(w, 24, "Issues", "%d", result.Issues)

	for _, c := range result.Checks {
		dotPrintf(w, 24, c.Name, "%d%%", int64(c.Percentage*100))
		if verbose && len(c.FileSummaries) > 0 {
			for _, f := range c.FileSummaries {
				_, _ = fmt.Fprintf(w, "\t%s\n", f.Filename)
				for _, e := range f.Errors {
					_, _ = fmt.Fprintf(w, "\t\tLine %d: %s\n", e.LineNumber, e.ErrorString)
				}
			}
		}
	}
}
