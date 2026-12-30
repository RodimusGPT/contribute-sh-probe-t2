package tests

import (
	"testing"

	uritemplate "github.com/RodimusGPT/uritemplate-t3"
	"github.com/RodimusGPT/uritemplate-t3/pkg/expand"
)

// Compile-time signature assertions only (G3 compliant: zero runtime stub error checks).
var (
	_ func(string, map[string]string) (string, error)       = expand.Expand
	_ func(string, map[string]string) (string, error)       = expand.ExpandSimple
	_ func(string) string                                   = expand.ExpandLiteral
	_ func(byte, string, map[string]string) (string, error) = expand.ExpandLevel2
	_ func(string) error                                    = expand.ValidateTemplate
)

func TestVersionEmbedded(t *testing.T) {
	if got := uritemplate.Version(); got == "" || got == "0.0.0" {
		t.Fatalf("unexpected embedded version: %q", got)
	}
}
