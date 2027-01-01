package check

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestActiveTools(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "project with spaces")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "flawed.go")
	source := `package flawed
import "fmt"
// ` + "obi" + `vous typo
func flawed(v int) {
	x := 1
	x = 2
	fmt.Println(x)
	fmt.Printf("%d", "wrong")
` + strings.Repeat("	if v > 1 { v++ }\n", 16) + "}\n"
	for name, content := range map[string]string{
		"go.mod":    "module example.com/flawed\n\ngo 1.27\n",
		"flawed.go": source,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	for _, name := range []string{"gofmt", "vet", "gocyclo", "misspell", "ineffassign"} {
		t.Run(name, func(t *testing.T) {
			score, failures, err := runTool(dir, []string{file}, name)
			if err != nil {
				t.Fatal(err)
			}
			if score >= 1 || len(failures) != 1 || len(failures[0].Errors) == 0 {
				t.Fatalf("score = %v, failures = %#v", score, failures)
			}
		})
	}
}

func TestCleanTools(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "clean.go")
	for name, content := range map[string]string{
		"go.mod":   "module example.com/clean\n\ngo 1.27\n",
		"clean.go": "package clean\n\nfunc Value() int { return 1 }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"gofmt", "vet", "gocyclo", "misspell", "ineffassign"} {
		t.Run(name, func(t *testing.T) {
			score, failures, err := runTool(dir, []string{file}, name)
			if err != nil || score != 1 || len(failures) != 0 {
				t.Fatalf("score = %v, failures = %#v, error = %v", score, failures, err)
			}
		})
	}
}

func TestMissingTool(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.go")
	if err := os.WriteFile(file, []byte("package test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if _, _, err := runTool(dir, []string{file}, "misspell"); err == nil {
		t.Fatal("missing tool should return an error")
	}
}

func TestLargeRepoSkips(t *testing.T) {
	for _, tt := range []struct {
		name  string
		files int
	}{{"misspell", 301}, {"ineffassign", 101}} {
		score, failures, err := runTool(t.TempDir(), make([]string, tt.files), tt.name)
		if err != nil || score != 1 || len(failures) != 0 {
			t.Fatalf("%s: score = %v, failures = %#v, error = %v", tt.name, score, failures, err)
		}
	}
}

func TestSingleFileScore(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.go")
	for _, tt := range []struct {
		source string
		want   float64
	}{
		// one newline, one gofmt issue
		{"package test\nfunc f( ) {}", 0},
		// two newlines, one gofmt issue
		{"package test\nfunc f( ) {}\n", 0.5},
	} {
		if err := os.WriteFile(file, []byte(tt.source), 0o600); err != nil {
			t.Fatal(err)
		}
		score, _, err := runTool(dir, []string{file}, "gofmt")
		if err != nil || score != tt.want {
			t.Fatalf("%q: score = %v, want %v, error = %v", tt.source, score, tt.want, err)
		}
	}
}

func TestParseVetOutput(t *testing.T) {
	output := fmt.Sprintf(
		`{"example":{"printf":[`+
			`{"posn":%q,"message":"bad format\n\twith detail"},`+
			`{"posn":"parser.y:12:3","message":"ignored line directive"},`+
			`{"posn":"-","message":"package finding"}`+
			`]}}`+"\n{}",
		"/tmp/a.go:8:2",
	)
	got, err := parseVetOutput(output)
	if err != nil || len(got) != 1 || got[0].line != 8 || got[0].message != "bad format\n\twith detail" {
		t.Fatalf("diagnostics = %#v, error = %v", got, err)
	}
}

func TestDiagnosticPattern(t *testing.T) {
	cases := []struct {
		name   string
		input  string
		want   diagnostic
		wantOK bool
	}{
		{
			name:   "file line col and message (misspell/ineffassign)",
			input:  `internal/check/tool.go:42:13: "` + "te" + `h" is a misspelling of "the"`,
			want:   diagnostic{file: "internal/check/tool.go", line: 42, message: `"` + "te" + `h" is a misspelling of "the"`},
			wantOK: true,
		},
		{
			name:   "file line without column",
			input:  "pkg/foo.go:9: exported function Foo should have comment",
			want:   diagnostic{file: "pkg/foo.go", line: 9, message: "exported function Foo should have comment"},
			wantOK: true,
		},
		{
			name:   "path with spaces and message with colons",
			input:  `/Users/dev/project with spaces/flawed.go:8:2: printf: %d expects int: got string`,
			want:   diagnostic{file: `/Users/dev/project with spaces/flawed.go`, line: 8, message: "printf: %d expects int: got string"},
			wantOK: true,
		},
		{
			name:   "windows drive-letter colon in path",
			input:  `C:\work\repo\main.go:15:4: ineffectual assignment to x`,
			want:   diagnostic{file: `C:\work\repo\main.go`, line: 15, message: "ineffectual assignment to x"},
			wantOK: true,
		},
		{
			name:   "position prefix with trailing colon (gocyclo/vet position)",
			input:  "/tmp/a.go:4:1:",
			want:   diagnostic{file: "/tmp/a.go", line: 4, message: ""},
			wantOK: true,
		},
		{
			name:   "rejects non-go file",
			input:  "README.md:3:1: typo",
			wantOK: false,
		},
		{
			name:   "rejects tool warning noise",
			input:  "warning: GOPATH set to GOROOT",
			wantOK: false,
		},
		{
			name:   "rejects package load error noise",
			input:  "-: could not load package",
			wantOK: false,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseDiagnostic(tt.input)
			if ok != tt.wantOK || got != tt.want {
				t.Fatalf("parseDiagnostic(%q) = (%#v, %v), want (%#v, %v)", tt.input, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestCycloPattern(t *testing.T) {
	cases := []struct {
		name           string
		input          string
		wantMatch      bool
		wantComplexity string
		wantFunc       string
		wantPos        string
	}{
		{
			name:           "top-level function",
			input:          "16 main run /tmp/main.go:10:1",
			wantMatch:      true,
			wantComplexity: "16",
			wantFunc:       "run",
			wantPos:        "/tmp/main.go:10:1",
		},
		{
			name:           "value receiver method",
			input:          "18 check (GoVet).Percentage internal/check/go_vet.go:20:1",
			wantMatch:      true,
			wantComplexity: "18",
			wantFunc:       "(GoVet).Percentage",
			wantPos:        "internal/check/go_vet.go:20:1",
		},
		{
			name:           "pointer receiver method with spaces in path",
			input:          "22 check (*GoVet).Percentage /Users/dev/project with spaces/go_vet.go:20:1",
			wantMatch:      true,
			wantComplexity: "22",
			wantFunc:       "(*GoVet).Percentage",
			wantPos:        "/Users/dev/project with spaces/go_vet.go:20:1",
		},
		{
			name:      "rejects gocyclo -avg summary line",
			input:     "Average: 2.5",
			wantMatch: false,
		},
		{
			name:      "rejects arbitrary warning line",
			input:     "gocyclo: warning",
			wantMatch: false,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			m := cycloPattern.FindStringSubmatch(tt.input)
			if (m != nil) != tt.wantMatch {
				t.Fatalf("cycloPattern.FindStringSubmatch(%q) = %#v, wantMatch = %v", tt.input, m, tt.wantMatch)
			}
			if !tt.wantMatch {
				return
			}
			if m[1] != tt.wantComplexity || m[2] != tt.wantFunc || m[3] != tt.wantPos {
				t.Fatalf("captures = %#v, want [%q, %q, %q]", m[1:], tt.wantComplexity, tt.wantFunc, tt.wantPos)
			}
		})
	}
}

func TestVetBuildFailure(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "broken.go")
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/broken\n\ngo 1.27\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("package broken\nfunc f() { undefined() }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := runTool(dir, []string{file}, "vet"); err == nil {
		t.Fatal("vet build failure should return an error")
	}
}

func TestMisspellChecksWholeSource(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.go")
	source := "package test\n\nvar Message = \"" + "obi" + "vous\"\n"
	if err := os.WriteFile(file, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	_, failures, err := runTool(dir, []string{file}, "misspell")
	if err != nil || len(failures) != 1 {
		t.Fatalf("misspell should check string literals: failures = %#v, error = %v", failures, err)
	}
}

func TestParseToolOutputSkipsNoise(t *testing.T) {
	output := "warning: something\n/tmp/a.go:2:3: issue\n\n-: could not load\n"
	got := parseToolOutput("misspell", output)
	if len(got) != 1 || got[0].file != "/tmp/a.go" || got[0].line != 2 || got[0].message != "issue" {
		t.Fatalf("diagnostics = %#v", got)
	}
	got = parseToolOutput("gocyclo", "Average: 2.5\n16 pkg f /tmp/a.go:4:1\n")
	if len(got) != 1 || got[0].line != 4 || got[0].message != "cyclomatic complexity 16 of function f() is high (> 15)" {
		t.Fatalf("diagnostics = %#v", got)
	}
}

// writeFakeTool installs a shell script named name as the only tool on PATH.
func writeFakeTool(t *testing.T, name, script string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
}

func TestFindingsExitCodes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("test helpers use shell scripts")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "a.go")
	if err := os.WriteFile(file, []byte("package test\n\nfunc f() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEST_TOOL_FILE", file)

	writeFakeTool(t, "ineffassign", "printf '%s:2:3: issue\\n' \"$TEST_TOOL_FILE\" >&2\nexit 3\n")
	score, failures, err := runTool(dir, []string{file}, "ineffassign")
	if err != nil || score >= 1 || len(failures) != 1 {
		t.Fatalf("score = %v, failures = %#v, error = %v", score, failures, err)
	}

	writeFakeTool(t, "ineffassign", "printf 'parser.y:12:3: issue in line-mapped generated file\\n' >&2\nexit 3\n")
	score, failures, err = runTool(dir, []string{file}, "ineffassign")
	if err != nil || score != 1 || len(failures) != 0 {
		t.Fatalf("score = %v, failures = %#v, error = %v", score, failures, err)
	}

	writeFakeTool(t, "ineffassign", "printf 'cannot load packages\\n' >&2\nexit 1\n")
	if _, _, err := runTool(dir, []string{file}, "ineffassign"); err == nil {
		t.Fatal("ineffassign load failure should return an error")
	}

	writeFakeTool(t, "gofmt", "printf '%s\\n' \"$TEST_TOOL_FILE\"\nexit 2\n")
	if _, _, err := runTool(dir, []string{file}, "gofmt"); err == nil {
		t.Fatal("gofmt failure should return an error even with output")
	}
}

func TestToolTimeout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("test helpers use shell scripts")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "a.go")
	if err := os.WriteFile(file, []byte("package test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	writeFakeTool(t, "gofmt", "/bin/sleep 1\n")
	original := toolTimeout
	toolTimeout = 10 * time.Millisecond
	t.Cleanup(func() { toolTimeout = original })
	if _, _, err := runTool(dir, []string{file}, "gofmt"); err == nil {
		t.Fatal("tool exceeding the timeout should return an error")
	}
}

func TestStderrDoesNotCorruptDiagnostics(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("test helpers use shell scripts")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "a.go")
	if err := os.WriteFile(file, []byte("package test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	writeFakeTool(t, "gofmt", "printf 'warning\\n' >&2\nprintf '%s\\n' \"$TEST_TOOL_FILE\"\n")
	t.Setenv("TEST_TOOL_FILE", file)
	_, failures, err := runTool(dir, []string{file}, "gofmt")
	if err != nil || len(failures) != 1 {
		t.Fatalf("failures = %#v, error = %v", failures, err)
	}
}
