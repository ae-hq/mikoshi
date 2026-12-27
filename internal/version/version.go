// Package version reports which build of Mikoshi is running.
package version

import (
	_ "embed"
	"runtime/debug"
	"strings"
)

// The VERSION file is also read by the docs site, so both always show the same
// version for the same commit.
//
//go:embed VERSION
var versionFile string

// commit is set at build time with -ldflags "-X .../version.commit=<sha>".
var commit string

const unknownCommit = "unknown"

// Info identifies a build.
type Info struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
}

// Get returns the version and commit of the running binary.
func Get() Info {
	return Info{Version: strings.TrimSpace(versionFile), Commit: resolveCommit()}
}

// String formats the build for a terminal.
func (i Info) String() string {
	return "mikoshi " + i.Version + " (" + i.Commit + ")"
}

func resolveCommit() string {
	if commit != "" {
		return commit
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return unknownCommit
	}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" {
			return setting.Value
		}
	}
	return unknownCommit
}
