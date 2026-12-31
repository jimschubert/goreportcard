package download

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestModuleName(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := r.URL
		switch u.Path {
		case "/github.com/user/module/@latest":
			fmt.Fprintf(w, `{"Version":"v0.1.0","Time":"2019-08-07T08:30:46Z"}`)
			return
		case "/github.com/user/module/@v/v0.1.0.mod":
			fmt.Fprintf(w, `module github.com/user/module`)
			return
		}
	}))
	defer ts.Close()

	c := NewProxyClient(ts.URL)

	got, err := c.ModuleName("github.com/user/module")
	if err != nil {
		t.Fatal(err)
	}

	want := "github.com/user/module"
	if got != want {
		t.Errorf("got module name = %q, want %q", got, want)
	}
}

func TestLatestVersion(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"Version":"v0.1.0","Time":"2019-08-07T08:30:46Z"}`)
	}))
	defer ts.Close()

	c := NewProxyClient(ts.URL)

	got, err := c.LatestVersion("github.com/user/module")
	if err != nil {
		t.Fatal(err)
	}

	want := "v0.1.0"
	if got != want {
		t.Errorf("got latest version = %q, want %q", got, want)
	}
}

func TestLatestVersionRejectsInvalidModuleVersion(t *testing.T) {
	zipRequested := false
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/github.com/user/module/@latest" {
			fmt.Fprint(w, `{"Version":"../../outside"}`)
			return
		}
		zipRequested = true
	}))
	defer ts.Close()

	c := NewProxyClient(ts.URL)
	if _, err := c.ProxyDownload("github.com/user/module"); err == nil {
		t.Fatal("ProxyDownload accepted a traversal version")
	}
	if zipRequested {
		t.Fatal("ProxyDownload requested a zip for an invalid version")
	}
}

func TestLatestVersionRejectsInvalidModulePath(t *testing.T) {
	requested := false
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested = true
	}))
	defer ts.Close()

	c := NewProxyClient(ts.URL)
	if _, err := c.LatestVersion("../outside"); err == nil {
		t.Fatal("LatestVersion accepted a traversal module path")
	}
	if requested {
		t.Fatal("LatestVersion requested a URL for an invalid module path")
	}
}

func TestProxyDownloadInvalidVersionDoesNotTouchOutsideFile(t *testing.T) {
	root := t.TempDir()
	workingDir := filepath.Join(root, "work")
	if err := os.MkdirAll(workingDir, 0755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(root, "outside")
	if err := os.WriteFile(outside, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(workingDir)
	if err := os.MkdirAll(reposDir, 0755); err != nil {
		t.Fatal(err)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"Version":"../../outside"}`)
	}))
	defer ts.Close()

	c := NewProxyClient(ts.URL)
	if _, err := c.ProxyDownload("github.com/user/module"); err == nil {
		t.Fatal("ProxyDownload accepted a traversal version")
	}
	got, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "keep" {
		t.Fatalf("outside file changed: got %q", got)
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
