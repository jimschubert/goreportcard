// Package report renders check results for the command line tools.
package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/jimschubert/goreportcard/internal/check"
)

// dotPrintf fills in the blank space between two strings with dots. The total
// length displayed is indicated by fullLen. The left string is specified by
// lfStr. The right string is formatted. At least two dots are shown, even if
// this means the total length exceeds fullLen.
func dotPrintf(w io.Writer, fullLen int, lfStr, rtFmtStr string, args ...any) {
	rtStr := fmt.Sprintf(rtFmtStr, args...)
	dotLen := max(fullLen-len(lfStr)-len(rtStr), 2)
	_, _ = fmt.Fprintf(w, "%s %s %s\n", lfStr, strings.Repeat(".", dotLen), rtStr)
}

// Text writes the plain text report. verbose includes the findings for each file.
func Text(w io.Writer, result check.ChecksResult, verbose bool) {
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
