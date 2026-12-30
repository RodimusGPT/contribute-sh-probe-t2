package expand

import "testing"

func TestExpandSimpleRaw(t *testing.T) {
	got, err := ExpandSimple("v", map[string]string{"v": "abc"})
	if err != nil || got != "abc" {
		t.Fatalf("got %q %v", got, err)
	}
}
