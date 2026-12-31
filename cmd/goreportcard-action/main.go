// Command goreportcard-action is the entrypoint of the GitHub Action defined in action.yml.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jimschubert/goreportcard/internal/check"
	"github.com/jimschubert/goreportcard/internal/report"
	"github.com/jimschubert/goreportcard/internal/version"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("goreportcard-action", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", ".", "Directory to grade")
	threshold := fs.Float64("threshold", 0, "Minimum passing grade percentage")
	noError := fs.Bool("no-error", false, "Never fail the step")

	// the runner passes action inputs as INPUT_* variables; explicit flags take precedence
	for name, env := range map[string]string{"dir": "INPUT_DIR", "threshold": "INPUT_THRESHOLD", "no-error": "INPUT_NO_ERROR"} {
		if value := os.Getenv(env); value != "" {
			if err := fs.Set(name, value); err != nil {
				annotate(stdout, "error", "invalid value %q for input %s: %v", value, strings.ToLower(strings.TrimPrefix(env, "INPUT_")), err)
				return 2
			}
		}
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}

	_, _ = fmt.Fprintln(stdout, version.String())

	// -no-error downgrades failures to warning annotations
	level, code := "error", 1
	if *noError {
		level, code = "warning", 0
	}

	result, err := check.Run(*dir, true)
	if err != nil {
		annotate(stdout, level, "could not check %s: %v", *dir, err)
		return code
	}

	report.Text(stdout, result, true)

	if result.Passes(*threshold) {
		return 0
	}
	if result.DidError {
		annotate(stdout, level, "one or more checks failed to run; the grade may be unreliable")
	}
	if result.Average*100 < *threshold {
		annotate(stdout, level, "grade %.1f%% is below threshold %.1f%%", result.Average*100, *threshold)
	}
	return code
}

// annotate writes a GitHub workflow command, escaping the message as the runner expects.
func annotate(w io.Writer, level, format string, args ...any) {
	message := strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(fmt.Sprintf(format, args...))
	_, _ = fmt.Fprintf(w, "::%s::%s\n", level, message)
}
