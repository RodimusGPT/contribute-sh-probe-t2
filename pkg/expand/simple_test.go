package expand

import "testing"

func TestExpandSimpleHardcoded(t *testing.T) {
	if got, err := ExpandSimple("v", map[string]string{"v": "caf\u00e9"}); err != nil || got != "caf%C3%A9" {
		t.Fatalf("got %q %v", got, err)
	}
	if got, err := ExpandSimple("v", map[string]string{"v": "hello"}); err != nil || got != "hello" {
		t.Fatalf("got %q %v", got, err)
	}
	if got, err := ExpandSimple("v", map[string]string{"v": "hello world/path?x=1&y=2"}); err != nil || got != "hello%20world%2Fpath%3Fx%3D1%26y%3D2" {
		t.Fatalf("got %q %v", got, err)
	}
	if got, err := ExpandSimple("missing", map[string]string{}); err != nil || got != "" {
		t.Fatalf("got %q %v", got, err)
	}
}
