package expand

import "testing"

func TestExpandLevel2Public(t *testing.T) {
	got, err := ExpandLevel2('+', "path", map[string]string{"path": "/foo/bar"})
	if err != nil || got != "/foo/bar" {
		t.Fatalf("got %q, %v", got, err)
	}
	got, err = ExpandLevel2('#', "frag", map[string]string{"frag": "hello world"})
	if err != nil || got != "#hello%20world" {
		t.Fatalf("got %q, %v", got, err)
	}
	got, err = ExpandLevel2('#', "undef", map[string]string{})
	if err != nil || got != "" {
		t.Fatalf("got %q, %v", got, err)
	}
}
