// Command goreportcard-action is the entrypoint of the GitHub Action defined in action.yml.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/jimschubert/goreportcard/internal/badge"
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
	badgeFile := fs.String("badge-file", "badge.json", "Shields.io endpoint badge JSON file")
	markdownFile := fs.String("markdown-file", "", "Markdown report file")

	// the runner passes action inputs as INPUT_* variables; explicit flags take precedence
	for name, env := range map[string]string{
		"dir":           "INPUT_DIR",
		"threshold":     "INPUT_THRESHOLD",
		"no-error":      "INPUT_NO_ERROR",
		"badge-file":    "INPUT_BADGE_FILE",
		"markdown-file": "INPUT_MARKDOWN_FILE",
	} {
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
	if strings.TrimSpace(*badgeFile) == "" {
		*badgeFile = "badge.json"
	}

	if markdownFile == nil || strings.TrimSpace(*markdownFile) == "" {
		markdownFile = new("")
	}

	_, _ = fmt.Fprintln(stdout, version.String())

	// -no-error downgrades failures to warning annotations
	level, code := "error", 1
	if *noError {
		level, code = "warning", 0
	}

	if *badgeFile == *markdownFile {
		annotate(stdout, level, "badge-file and markdown-file cannot be the same file")
		return code
	}

	result, runErr := check.Run(*dir)
	if runErr != nil {
		// result is a struct and won't be nil, but it may contain partial results if some checks ran successfully
		// we want to keep those partial results and report them (e.g. in markdown output).
		// DidError will populate if a check failed, but if Run itself fails we treat that as an error as well.
		//goland:noinspection GoDfaErrorMayBeNotNil
		result.DidError = true
		annotate(stdout, level, "could not fully check %s: %v", *dir, runErr)
	} else {
		report.Text(stdout, result, true)
	}

	if err := writeArtifacts(*dir, *badgeFile, *markdownFile, result); err != nil {
		annotate(stdout, level, "%v", err)
		return code
	}
	if runErr != nil {
		return code
	}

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

func writeArtifacts(dir, badgeFile, markdownFile string, result check.ChecksResult) error {
	rootAbs, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("invalid directory %s: %w", dir, err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("could not open directory %s: %w", dir, err)
	}
	defer root.Close()

	badgeData, err := badge.EndpointJSON(result)
	if err != nil {
		return fmt.Errorf("could not marshal badge JSON: %w", err)
	}
	badgePath, err := writeFileWithin(root, rootAbs, badgeFile, badgeData)
	if err != nil {
		return fmt.Errorf("could not write badge file %s: %w", badgeFile, err)
	}
	if err := writeOutput("badge", actionOutputPath(dir, badgePath)); err != nil {
		return fmt.Errorf("could not write action output: %w", err)
	}
	var badgeOutput struct {
		Message string `json:"message"`
		Color   string `json:"color"`
	}
	if err := json.Unmarshal(badgeData, &badgeOutput); err != nil {
		return fmt.Errorf("could not parse badge JSON: %w", err)
	}
	if err := writeOutput("message", badgeOutput.Message); err != nil {
		return fmt.Errorf("could not write action output: %w", err)
	}
	if err := writeOutput("color", badgeOutput.Color); err != nil {
		return fmt.Errorf("could not write action output: %w", err)
	}

	var markdown bytes.Buffer
	report.Markdown(&markdown, result, true)
	if err := writeStepSummary(markdown.String()); err != nil {
		return fmt.Errorf("could not write step summary: %w", err)
	}

	// whether or not to write the markdown to a file
	if markdownFile != "" {
		markdownPath, err := writeFileWithin(root, rootAbs, markdownFile, markdown.Bytes())
		if err != nil {
			return fmt.Errorf("could not write markdown file %s: %w", markdownFile, err)
		}
		if err := writeOutput("markdown", actionOutputPath(dir, markdownPath)); err != nil {
			return fmt.Errorf("could not write action output: %w", err)
		}
	}
	return nil
}

// writeFileWithin writes data to target confined beneath root, creating parent directories as needed.
// target may be relative to root or an absolute path beneath rootAbs.
func writeFileWithin(root *os.Root, rootAbs, target string, data []byte) (string, error) {
	rel := filepath.Clean(target)
	if filepath.IsAbs(rel) {
		var err error
		if rel, err = filepath.Rel(rootAbs, rel); err != nil {
			return "", err
		}
	}
	if !filepath.IsLocal(rel) || rel == "." {
		return "", fmt.Errorf("path %q is outside %q", target, rootAbs)
	}
	if parent := filepath.Dir(rel); parent != "." {
		if err := root.MkdirAll(parent, 0o755); err != nil {
			return "", err
		}
	}
	if err := root.WriteFile(rel, data, 0o644); err != nil {
		return "", err
	}
	return filepath.Join(rootAbs, rel), nil
}

// actionOutputPath returns a workspace-relative path for GITHUB_OUTPUT when writtenAbs lies within
// GITHUB_WORKSPACE (or within the working directory when dir is relative), so paths written inside
// a Docker action container (/github/workspace/...) remain valid on the host runner.
func actionOutputPath(dir, writtenAbs string) string {
	canonicalWritten := writtenAbs
	if resolved, err := filepath.EvalSymlinks(writtenAbs); err == nil {
		canonicalWritten = resolved
	}
	if ws := os.Getenv("GITHUB_WORKSPACE"); ws != "" {
		if rel, ok := relWithinBase(ws, canonicalWritten); ok {
			return rel
		}
	}
	if !filepath.IsAbs(dir) {
		if wd, err := os.Getwd(); err == nil {
			if rel, ok := relWithinBase(wd, canonicalWritten); ok {
				return rel
			}
		}
	}
	return writtenAbs
}

func relWithinBase(base, targetAbs string) (string, bool) {
	baseAbs, err := filepath.Abs(base)
	if err != nil {
		return "", false
	}
	if resolved, err := filepath.EvalSymlinks(baseAbs); err == nil {
		baseAbs = resolved
	}
	rel, err := filepath.Rel(baseAbs, targetAbs)
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return "", false
	}
	return rel, true
}

// annotate writes a GitHub workflow command, escaping the message as the runner expects.
func annotate(w io.Writer, level, format string, args ...any) {
	message := strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(fmt.Sprintf(format, args...))
	_, _ = fmt.Fprintf(w, "::%s::%s\n", level, message)
}

// writeOutput programmatically does the equivalent of `echo "name=value" >> $GITHUB_OUTPUT`.
// See: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/pass-job-outputs
func writeOutput(name, value string) error {
	if strings.ContainsAny(value, "\r\n") {
		return fmt.Errorf("output %q contains a newline", name)
	}
	path := os.Getenv("GITHUB_OUTPUT")
	if path == "" {
		return nil
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	_, _ = fmt.Fprintf(file, "%s=%s\n", name, value)
	return nil
}

// writeStepSummary programmatically does the equivalent of `echo "value" >> $GITHUB_STEP_SUMMARY`.
// See: https://oneuptime.com/blog/post/2026-01-30-github-actions-step-summary/view
func writeStepSummary(value string) error {
	path := os.Getenv("GITHUB_STEP_SUMMARY")
	if path == "" {
		return nil
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	_, _ = fmt.Fprintf(file, "%s\n", value)
	return nil
}
