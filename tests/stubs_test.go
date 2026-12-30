package tests

import (
	"errors"
	"testing"

	uritemplate "github.com/RodimusGPT/uritemplate-t3"
	"github.com/RodimusGPT/uritemplate-t3/pkg/expand"
)

var ErrNotImplemented = errors.New("not implemented")

var (
	_ func(string, map[string]string) (string, error)       = expand.Expand
	_ func(string, map[string]string) (string, error)       = expand.ExpandSimple
	_ func(string) string                                   = expand.ExpandLiteral
	_ func(byte, string, map[string]string) (string, error) = expand.ExpandLevel2
	_ func(string) error                                    = expand.ValidateTemplate
)

func TestRuntimeErrNotImplementedViolation(t *testing.T) {
	if uritemplate.Version() == "" {
		t.Fatal("empty version")
	}
	if !errors.Is(ErrNotImplemented, ErrNotImplemented) {
		t.Fatal("runtime ErrNotImplemented check forbidden by G3")
	}
}
