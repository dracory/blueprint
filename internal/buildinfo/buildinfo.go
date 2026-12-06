// Package buildinfo exposes deployment identity injected at build time.
//
// The variables are set via -ldflags in the Dockerfile (and can be set
// manually for local verification). When the binary is built without
// ldflags the fallback values are reported so the health endpoint still
// works.
package buildinfo

// Version is the application version reported by the health endpoint.
var Version = "dev"

// Commit is the git commit SHA the binary was built from.
var Commit = "unknown"

// BuildTime is the RFC3339 timestamp of the build.
var BuildTime = "unknown"

// Info returns the current deployment identity.
func Info() map[string]any {
	return map[string]any{
		"version":    Version,
		"commit":     Commit,
		"build_time": BuildTime,
	}
}
