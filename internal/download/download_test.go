package download

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClean(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"github.com/foo/bar", "github.com/foo/bar"},
		{"https://github.com/foo/bar", "github.com/foo/bar"},
		{"https://user@github.com/foo/bar", "github.com/foo/bar"},
		{"github.com/foo/bar/v2", "github.com/foo/bar/v2"},
		{"https://github.com/foo/bar/v2", "github.com/foo/bar/v2"},
		{"https://user@github.com/foo/bar/v2", "github.com/foo/bar/v2"},
	}

	for _, tt := range cases {
		got := Clean(tt.path)

		if got != tt.want {
			t.Errorf("Clean(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

func TestRepoDir(t *testing.T) {
	// Run inside a temp dir (symlinked on macOS) where reposDir does not yet exist.
	t.Chdir(t.TempDir())

	tests := []struct {
		path    string
		version string
		want    string
		wantErr bool
	}{
		{"github.com/foo/bar", "v0.1.0", "_repos/src/github.com/foo/bar@v0.1.0", false},
		{"../outside", "v1.0.0", "", true},
		{"github.com/user/module", "../../outside", "", true},
		{"/tmp/outside", "v1.0.0", "", true},
	}

	for _, tc := range tests {
		got, err := RepoDir(tc.path, tc.version)
		if (err != nil) != tc.wantErr {
			t.Errorf("RepoDir(%q, %q) error = %v, wantErr %v", tc.path, tc.version, err, tc.wantErr)
			continue
		}
		if err == nil && got != tc.want {
			t.Errorf("RepoDir(%q, %q) = %q, want %q", tc.path, tc.version, got, tc.want)
		}
	}
}

func TestRemoveRepoDir(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join(reposDir, "github.com", "user", "module@v1.0.0")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "file"), []byte("content"), 0600); err != nil {
		t.Fatal(err)
	}

	if err := RemoveRepoDir(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("repository directory still exists or stat failed: %v", err)
	}
	if err := RemoveRepoDir(dir); err != nil {
		t.Fatalf("removing a missing repository: %v", err)
	}
}

func TestRemoveRepoDirRejectsOutsideAndRoot(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(reposDir, 0755); err != nil {
		t.Fatal(err)
	}
	outside := "outside"
	if err := os.WriteFile(outside, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{reposDir, outside, filepath.Join(reposDir, "..", "..", outside)} {
		if err := RemoveRepoDir(dir); err == nil {
			t.Errorf("RemoveRepoDir(%q) succeeded, want error", dir)
		}
	}
	if got, err := os.ReadFile(outside); err != nil || string(got) != "keep" {
		t.Fatalf("outside file changed: %q, %v", got, err)
	}
}

func TestRemoveRepoDirDoesNotFollowOutsideSymlink(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(reposDir, 0755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.MkdirAll(outside, 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(outside, "keep")
	if err := os.WriteFile(file, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(reposDir, "link")); err != nil {
		t.Fatal(err)
	}

	if err := RemoveRepoDir(filepath.Join(reposDir, "link", "keep")); err == nil {
		t.Fatal("RemoveRepoDir followed an outside symlink")
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != "keep" {
		t.Fatalf("outside file changed: %q, %v", got, err)
	}
}
