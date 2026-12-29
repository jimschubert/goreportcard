package check

import (
	"fmt"
	"os"
	"os/exec"
	"testing"
)

// TestMain installs the tools pinned in go.mod to a temporary directory and puts it first on PATH,
// because the checks (and gometalinter itself) look up each tool by name.
func TestMain(m *testing.M) {
	os.Exit(runWithTools(m))
}

func runWithTools(m *testing.M) int {
	bin, err := os.MkdirTemp("", "goreportcard-tools-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not create tools dir:", err)
		return 1
	}
	defer os.RemoveAll(bin)

	cmd := exec.Command("go", "install", "tool")
	cmd.Env = append(os.Environ(), "GOBIN="+bin)
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "could not install tools: %v\n%s", err, out)
		return 1
	}

	if err := os.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH")); err != nil {
		fmt.Fprintln(os.Stderr, "could not set PATH:", err)
		return 1
	}

	return m.Run()
}
