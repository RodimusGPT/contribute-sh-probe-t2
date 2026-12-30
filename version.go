package uritemplate

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var rawVersion string

// Version returns the trimmed semantic version embedded from VERSION.
func Version() string {
	return strings.TrimSpace(rawVersion)
}
