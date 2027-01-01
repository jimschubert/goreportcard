package report

import (
	"bytes"
	"testing"

	"github.com/jimschubert/goreportcard/internal/check"
)

func TestMarkdown(t *testing.T) {
	type args struct {
		result  check.ChecksResult
		verbose bool
	}
	tests := []struct {
		name  string
		args  args
		wantW string
	}{
		{
			name: "basic",
			args: args{
				result: check.ChecksResult{
					Grade:    "A",
					Average:  0.90,
					Files:    10,
					Issues:   1,
					DidError: false,
					Checks: []check.Score{
						{
							Name:        "Check1",
							Description: "Description1",
							Weight:      1.0,
							Percentage:  0.90,
							FileSummaries: []check.FileSummary{
								{
									Filename: "file1.go",
									Errors: []check.Error{
										{
											LineNumber:  10,
											ErrorString: "Error1",
										},
									},
								},
							},
						},
					},
				},
				verbose: true,
			},
			wantW: `## Grade: A 90.0%
## Files: 10
## Issues: 1

## Checks
### Check1: 90%
- file1.go
  - Line 10: Error1
`,
		},
		{
			name: "check error",
			args: args{
				result: check.ChecksResult{
					Grade:    "A",
					Average:  0.90,
					Files:    10,
					Issues:   0,
					DidError: true,
					Checks: []check.Score{
						{
							Name:       "go vet",
							Percentage: 0.0,
							Error:      "go vet: executable file not found",
						},
					},
				},
				verbose: false,
			},
			wantW: `## Grade: A 90.0%
## Files: 10
## Issues: 0

> [!WARNING]
> One or more checks failed to run; the grade may be unreliable

## Checks
### go vet: 0%

> [!WARNING]
> go vet: executable file not found
`,
		},
		{
			name: "multiline check error",
			args: args{
				result: check.ChecksResult{
					Grade:    "B",
					Average:  0.80,
					Files:    4,
					Issues:   0,
					DidError: true,
					Checks: []check.Score{
						{
							Name:       "go_vet",
							Percentage: 0.0,
							Error:      "go vet: exit status 1: # example.com/foo\n./foo.go:4:2: undefined: x\n# example.com/bar\n./bar.go:2:2: undefined: y",
						},
					},
				},
				verbose: true,
			},
			wantW: `## Grade: B 80.0%
## Files: 4
## Issues: 0

> [!WARNING]
> One or more checks failed to run; the grade may be unreliable

## Checks
### go_vet: 0%

> [!WARNING]
> go vet: exit status 1: # example.com/foo
> ./foo.go:4:2: undefined: x
> \# example.com/bar
> ./bar.go:2:2: undefined: y
`,
		},
		{
			name: "fatal error without checks",
			args: args{
				result: check.ChecksResult{
					DidError: true,
				},
				verbose: true,
			},
			wantW: `## Grade: N/A
## Files: 0
## Issues: 0

> [!WARNING]
> One or more checks failed to run; the grade may be unreliable
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &bytes.Buffer{}
			Markdown(w, tt.args.result, tt.args.verbose)
			if gotW := w.String(); gotW != tt.wantW {
				t.Errorf("Markdown() = %v, want %v", gotW, tt.wantW)
			}
		})
	}
}
