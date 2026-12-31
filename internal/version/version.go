package version

import (
	"fmt"
	"runtime/debug"
)

const (
	defaultVersionValue = "dev"
	defaultCommitValue  = "unknown SHA"
)

// Version and Commit may be set at build time with linker flags.
var (
	Version = defaultVersionValue
	Commit  = defaultCommitValue
)

var readBuildInfo = debug.ReadBuildInfo

// String returns the version and commit, falling back to Go build metadata.
func String() string {
	versionValue, commitValue := Version, Commit

	if versionValue == defaultVersionValue && commitValue == defaultCommitValue {
		if info, ok := readBuildInfo(); ok && info != nil {
			if buildVersion := info.Main.Version; buildVersion != "" && buildVersion != "(devel)" {
				versionValue = buildVersion
			}
			for _, setting := range info.Settings {
				if setting.Key == "vcs.revision" {
					commitValue = setting.Value
					if len(commitValue) > 7 {
						commitValue = commitValue[:7]
					}
					break
				}
			}
		}
	}

	return fmt.Sprintf("%s (%s)", versionValue, commitValue)
}
