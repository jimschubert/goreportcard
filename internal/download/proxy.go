package download

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/mod/module"
)

const (
	reposDir = "_repos/src"
)

type moduleVersion struct {
	Version string
}

// ProxyClient is a client for the module proxy
type ProxyClient struct {
	URL string
}

// NewProxyClient returns a new ProxyClient
func NewProxyClient(url string) ProxyClient {
	return ProxyClient{URL: url}
}

// ModuleName gets the name of a module from the proxy
func (c *ProxyClient) ModuleName(path string) (string, error) {
	lowerPath := strings.ToLower(path)

	ver, err := c.LatestVersion(path)
	if err != nil {
		return "", err
	}

	u := c.modURL(lowerPath, ver)
	resp, err := http.Get(u)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("could not get module name from %s", u)
	}

	sp := strings.Split(string(b), "\n")
	if len(sp) == 0 {
		return "", fmt.Errorf("empty go.mod")
	}

	mn := strings.Fields(sp[0])
	if len(mn) != 2 {
		return "", fmt.Errorf("invalid go.mod: %s", mn)
	}

	return mn[1], nil
}

// LatestVersion gets the latest module version from the proxy
func (c *ProxyClient) LatestVersion(path string) (string, error) {
	if err := module.CheckPath(path); err != nil {
		return "", fmt.Errorf("invalid module path %q: %w", path, err)
	}

	lowerPath := strings.ToLower(path)
	u := c.latestURL(lowerPath)
	resp, err := http.Get(u)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("could not get latest module version from %s", u)
	}

	var mv moduleVersion

	err = json.NewDecoder(resp.Body).Decode(&mv)
	if err != nil {
		return "", err
	}

	if err := module.Check(path, mv.Version); err != nil {
		return "", fmt.Errorf("invalid module version %q for %q: %w", mv.Version, path, err)
	}

	return mv.Version, nil
}

// ProxyDownload downloads a package from proxy.golang.org
func (c *ProxyClient) ProxyDownload(path string) (version string, err error) {
	lowerPath := strings.ToLower(path)

	ver, err := c.LatestVersion(path)
	if err != nil {
		return "", err
	}

	resp, err := http.Get(c.zipURL(lowerPath, ver))
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}

	if _, err := RepoDir(path, ver); err != nil {
		return "", err
	}

	out, err := os.CreateTemp(reposDir, "download-*.zip")
	if err != nil {
		return "", err
	}

	zipPath := out.Name()
	defer func() {
		if cleanupErr := os.Remove(zipPath); cleanupErr != nil && !os.IsNotExist(cleanupErr) {
			err = errors.Join(err, cleanupErr)
		}
	}()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		_ = out.Close()
		return "", err
	}
	if err := out.Close(); err != nil {
		return "", err
	}

	// err = os.RemoveAll(filepath.Join(reposDir, path, "@"+ver))
	// if err != nil {
	// 	return "", err
	// }

	cmd := exec.Command("unzip", "-o", zipPath, "-d", reposDir)

	err = cmd.Run()
	if err != nil {
		return "", err
	}

	// err = os.Rename(filepath.Join(reposDir, lowerPath+"@"+ver), filepath.Join(reposDir, lowerPath))
	// if err != nil {
	// 	return "", err
	// }

	return ver, nil
}

// RepoDir returns the checked-out module directory beneath reposDir.
func RepoDir(path, version string) (string, error) {
	if err := module.Check(path, version); err != nil {
		return "", fmt.Errorf("invalid module path/version %q@%q: %w", path, version, err)
	}

	root, err := filepath.Abs(reposDir)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(reposDir, strings.ToLower(path)+"@"+version)
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, absDir)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("module directory %q is outside %q", absDir, root)
	}

	return dir, nil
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

func (c *ProxyClient) latestURL(module string) string {
	return fmt.Sprintf("%s/%s/@latest", c.URL, module)
}

func (c *ProxyClient) zipURL(module, version string) string {
	return fmt.Sprintf("%s/%s/@v/%s.zip", c.URL, module, version)
}

func (c *ProxyClient) modURL(module, version string) string {
	return fmt.Sprintf("%s/%s/@v/%s.mod", c.URL, module, version)
}
