package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/jimschubert/goreportcard/internal/check"
)

// Markdown writes the markdown report. verbose includes the findings for each file.
func Markdown(w io.Writer, result check.ChecksResult, verbose bool) {
	if result.Grade == "" {
		_, _ = fmt.Fprintln(w, "## Grade: N/A")
	} else {
		_, _ = fmt.Fprintf(w, "## Grade: %s %.1f%%\n", result.Grade, result.Average*100)
	}
	_, _ = fmt.Fprintf(w, "## Files: %d\n", result.Files)
	_, _ = fmt.Fprintf(w, "## Issues: %d\n", result.Issues)

	if result.DidError {
		writeWarning(w, "One or more checks failed to run; the grade may be unreliable")
	}

	if len(result.Checks) == 0 {
		return
	}

	_, _ = fmt.Fprintf(w, "\n## Checks\n")

	for _, c := range result.Checks {
		_, _ = fmt.Fprintf(w, "### %s: %d%%\n", c.Name, int64(c.Percentage*100))
		if verbose && len(c.FileSummaries) > 0 {
			for _, f := range c.FileSummaries {
				_, _ = fmt.Fprintf(w, "- %s\n", f.Filename)
				for _, e := range f.Errors {
					_, _ = fmt.Fprintf(w, "  - Line %d: %s\n", e.LineNumber, e.ErrorString)
				}
			}
		}

		if c.Error != "" {
			writeWarning(w, c.Error)
		}
	}
}

func writeWarning(w io.Writer, msg string) {
	_, _ = fmt.Fprintln(w, "\n> [!WARNING]")
	for line := range strings.SplitSeq(strings.TrimRight(msg, "\r\n"), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			_, _ = fmt.Fprintln(w, ">")
			continue
		}
		if strings.HasPrefix(line, "#") {
			line = `\` + line
		}
		_, _ = fmt.Fprintf(w, "> %s\n", line)
	}
}
