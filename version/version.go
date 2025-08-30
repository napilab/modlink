// Package version provides build-time version information
package version

import (
	"fmt"
	"runtime"
)

// Build information set via ldflags during compilation
var (
	version   = "dev"
	commit    = "unknown"
	date      = "unknown"
	buildMode = "unknown"
)

// Info represents version information
type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	Date      string `json:"date"`
	BuildMode string `json:"buildMode"`
	GoVersion string `json:"goVersion"`
	Platform  string `json:"platform"`
}

// Get returns the version information
func Get() Info {
	return Info{
		Version:   version,
		Commit:    commit,
		Date:      date,
		BuildMode: buildMode,
		GoVersion: runtime.Version(),
		Platform:  fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
	}
}

// String returns a formatted version string
func (i Info) String() string {
	return fmt.Sprintf("%s (%s) built on %s [%s] with %s for %s",
		i.Version, i.Commit, i.Date, i.BuildMode, i.GoVersion, i.Platform)
}

// Short returns a short version string
func Short() string {
	return version
}

// Full returns the full version information as a string
func Full() string {
	return Get().String()
}
