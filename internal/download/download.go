package download

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/module"
)

const (
	reposDir = "_repos/src"
)

// Clean trims any URL parts, like the scheme or username, that might be present
// in a user-submitted URL
func Clean(path string) string {
	return trimUsername(trimScheme(path))
}

// RepoDir returns the checked-out module directory beneath reposDir.
func RepoDir(path, version string) (string, error) {
	if err := module.Check(path, version); err != nil {
		return "", fmt.Errorf("invalid module path/version %q@%q: %w", path, version, err)
	}

	sub := strings.ToLower(path) + "@" + version
	if !filepath.IsLocal(sub) || sub == "." {
		return "", fmt.Errorf("module directory %q is outside %q", sub, reposDir)
	}

	return filepath.Join(reposDir, sub), nil
}

// RemoveRepoDir removes a repository directory without following paths outside reposDir.
func RemoveRepoDir(dir string) error {
	rel, err := filepath.Rel(reposDir, dir)
	if err != nil {
		return err
	}
	if !filepath.IsLocal(rel) || rel == "." {
		return fmt.Errorf("module directory %q is outside %q", dir, reposDir)
	}

	root, err := os.OpenRoot(reposDir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer root.Close()

	return root.RemoveAll(rel)
}

// trimScheme removes a scheme (e.g. https://) from the URL for more
// convenient pasting from browsers.
func trimScheme(repo string) string {
	schemeSep := "://"
	_, after, ok := strings.Cut(repo, schemeSep)
	if ok {
		return after
	}

	return repo
}

// trimUsername removes the username for a URL, if it is present
func trimUsername(repo string) string {
	usernameSep := "@"
	_, after, ok := strings.Cut(repo, usernameSep)
	if ok {
		return after
	}

	return repo
}
