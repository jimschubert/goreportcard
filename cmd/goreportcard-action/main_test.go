package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jimschubert/goreportcard/internal/check"
)

func TestWriteFileWithin(t *testing.T) {
	rootDir := t.TempDir()
	outsideDir := t.TempDir()

	root, err := os.OpenRoot(rootDir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{name: "relative", path: "badge.json"},
		{name: "nested relative", path: filepath.Join("reports", "nested", "badge.json")},
		{name: "absolute inside", path: filepath.Join(rootDir, "inside", "badge.json")},
		{name: "parent traversal", path: filepath.Join("..", "badge.json"), wantErr: true},
		{name: "absolute outside", path: filepath.Join(outsideDir, "badge.json"), wantErr: true},
		{name: "root itself", path: ".", wantErr: true},
		{name: "empty path", path: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := writeFileWithin(root, rootDir, tt.path, []byte("ok"))
			if (err != nil) != tt.wantErr {
				t.Fatalf("writeFileWithin(%q) error = %v, wantErr %v", tt.path, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !filepath.IsAbs(got) {
				t.Errorf("writeFileWithin(%q) = %q, want absolute path", tt.path, got)
			}
			data, err := os.ReadFile(got)
			if err != nil {
				t.Fatalf("reading written file %q: %v", got, err)
			}
			if string(data) != "ok" {
				t.Errorf("file content = %q, want %q", data, "ok")
			}
		})
	}
}

func TestWriteFileWithinRejectsOutsideSymlinks(t *testing.T) {
	rootDir := t.TempDir()
	outsideDir := t.TempDir()

	if err := os.Symlink(outsideDir, filepath.Join(rootDir, "dir-link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outsideDir, "dangling.json"), filepath.Join(rootDir, "file-link.json")); err != nil {
		t.Fatal(err)
	}

	root, err := os.OpenRoot(rootDir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	for _, target := range []string{
		filepath.Join("dir-link", "badge.json"),
		"file-link.json",
	} {
		if _, err := writeFileWithin(root, rootDir, target, []byte("escape")); err == nil {
			t.Errorf("writeFileWithin(%q) succeeded, expected symlink escape error", target)
		}
	}

	entries, err := os.ReadDir(outsideDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("unexpected files created outside root: %v", entries)
	}
}

func TestWriteArtifacts(t *testing.T) {
	workspaceDir := t.TempDir()
	subDir := filepath.Join(workspaceDir, "submod")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	outputFile := filepath.Join(t.TempDir(), "github_output")
	summaryFile := filepath.Join(t.TempDir(), "github_summary")
	t.Setenv("GITHUB_WORKSPACE", workspaceDir)
	t.Setenv("GITHUB_OUTPUT", outputFile)
	t.Setenv("GITHUB_STEP_SUMMARY", summaryFile)
	t.Chdir(workspaceDir)

	result := check.ChecksResult{Grade: check.GradeA, Average: 0.95}
	badgeRel := filepath.Join("out", "badge.json")
	markdownRel := filepath.Join("out", "report.md")
	if err := writeArtifacts("submod", badgeRel, markdownRel, result); err != nil {
		t.Fatalf("writeArtifacts() error = %v", err)
	}

	for _, rel := range []string{badgeRel, markdownRel} {
		if _, err := os.Stat(filepath.Join(subDir, rel)); err != nil {
			t.Errorf("expected artifact %q to exist: %v", rel, err)
		}
	}

	out, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatal(err)
	}
	wantOut := "badge=" + filepath.Join("submod", badgeRel) + "\n" +
		"message=A\n" +
		"color=green\n" +
		"markdown=" + filepath.Join("submod", markdownRel) + "\n"
	if string(out) != wantOut {
		t.Errorf("GITHUB_OUTPUT = %q, want %q", string(out), wantOut)
	}

	summary, err := os.ReadFile(summaryFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(summary), "## Grade: A 95.0%") {
		t.Errorf("GITHUB_STEP_SUMMARY = %q, expected grade heading", string(summary))
	}

	t.Run("omits markdown output when markdownFile is empty", func(t *testing.T) {
		onlyBadgeOutput := filepath.Join(t.TempDir(), "github_output_badge_only")
		t.Setenv("GITHUB_OUTPUT", onlyBadgeOutput)
		if err := writeArtifacts("submod", "badge.json", "", result); err != nil {
			t.Fatalf("writeArtifacts() error = %v", err)
		}
		got, err := os.ReadFile(onlyBadgeOutput)
		if err != nil {
			t.Fatal(err)
		}
		want := "badge=" + filepath.Join("submod", "badge.json") + "\n" +
			"message=A\n" +
			"color=green\n"
		if string(got) != want {
			t.Errorf("GITHUB_OUTPUT = %q, want %q", string(got), want)
		}
	})
}

func TestActionOutputPath(t *testing.T) {
	workspaceDir := t.TempDir()
	outsideDir := t.TempDir()
	insideFile := filepath.Join(workspaceDir, "badge.json")
	if err := os.WriteFile(insideFile, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	outsideFile := filepath.Join(outsideDir, "badge.json")
	if err := os.WriteFile(outsideFile, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("relative to GITHUB_WORKSPACE even when dir is absolute", func(t *testing.T) {
		t.Setenv("GITHUB_WORKSPACE", workspaceDir)
		if got := actionOutputPath(workspaceDir, insideFile); got != "badge.json" {
			t.Errorf("actionOutputPath() = %q, want %q", got, "badge.json")
		}
	})

	t.Run("relative to cwd when GITHUB_WORKSPACE unset and dir is relative", func(t *testing.T) {
		t.Setenv("GITHUB_WORKSPACE", "")
		t.Chdir(workspaceDir)
		if got := actionOutputPath(".", insideFile); got != "badge.json" {
			t.Errorf("actionOutputPath() = %q, want %q", got, "badge.json")
		}
	})

	t.Run("falls back to absolute path outside workspace", func(t *testing.T) {
		t.Setenv("GITHUB_WORKSPACE", workspaceDir)
		if got := actionOutputPath(outsideDir, outsideFile); got != outsideFile {
			t.Errorf("actionOutputPath() = %q, want %q", got, outsideFile)
		}
	})
}
