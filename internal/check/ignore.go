package check

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"
)

// modIgnores finds the module containing dir, by looking for the nearest go.mod in dir or its parents,
// and returns the absolute module root and the paths of its `ignore` directives.
// If there is no (parsable) go.mod, the module root is empty and the ignores are nil.
func modIgnores(dir string) (string, []string) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", nil
	}
	for cur := abs; ; {
		data, readErr := os.ReadFile(filepath.Join(cur, "go.mod"))
		if readErr == nil {
			f, parseErr := modfile.ParseLax("go.mod", data, nil)
			if parseErr != nil {
				return "", nil
			}
			var ignores []string
			for _, ig := range f.Ignore {
				ignores = append(ignores, ig.Path)
			}
			return cur, ignores
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", nil
		}
		cur = parent
	}
}

// isIgnored reports whether modRelativeFile is defined in the ignore directive.
// Paths starting with "./" match only from the module root; others match at any depth.
func isIgnored(modRelativeFile string, ignores []string) bool {
	for _, p := range ignores {
		if after, ok := strings.CutPrefix(p, "./"); ok {
			// only match from the module root
			if modRelativeFile == path.Clean(after) {
				return true
			}
			continue
		}
		p = path.Clean(p)
		// match at any depth
		if modRelativeFile == p || strings.HasSuffix(modRelativeFile, "/"+p) {
			return true
		}
	}
	return false
}

func hasGoMod(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "go.mod"))
	return err == nil
}
