package expand

import "testing"

func TestExpandLevel2Plus(t *testing.T) {
	got, err := ExpandLevel2('+', "v", map[string]string{"v": "a%2Fb%zz%"})
	if err != nil || got != "a%2Fb%25zz%25" {
		t.Fatalf("pct: %q %v", got, err)
	}
	cases := []struct {
		name string
		varn string
		val  string
		ok   bool
		want string
	}{
		{"path", "path", "/foo/bar", true, "/foo/bar"},
		{"reserved", "reserved", "hello world/:?#[]@!$&'()*+,;=", true, "hello%20world/:?#[]@!$&'()*+,;="},
		{"empty", "empty", "", true, ""},
		{"undef", "missing", "", false, ""},
		{"lower", "v", "%2f%ab", true, "%2f%ab"},
		{"upper", "v", "%2F%AB", true, "%2F%AB"},
		{"short", "v", "%A", true, "%25A"},
		{"badhex", "v", "%AG%aG", true, "%25AG%25aG"},
		{"unicode", "v", "é", true, "%C3%A9"},
		{"tilde", "v", "a~b_c-d.e", true, "a~b_c-d.e"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vars := map[string]string{}
			if tc.ok {
				vars[tc.varn] = tc.val
			}
			got, err := ExpandLevel2('+', tc.varn, vars)
			if err != nil || got != tc.want {
				t.Fatalf("got %q err %v want %q", got, err, tc.want)
			}
		})
	}
	if got, err := ExpandLevel2('+', "v", nil); err != nil || got != "" {
		t.Fatalf("nil map: %q %v", got, err)
	}
}

func TestExpandLevel2Hash(t *testing.T) {
	got, err := ExpandLevel2('#', "frag", map[string]string{"frag": "x/y z"})
	if err != nil || got != "#x/y%20z" {
		t.Fatalf("frag: %q %v", got, err)
	}
	got, err = ExpandLevel2('#', "empty", map[string]string{"empty": ""})
	if err != nil || got != "#" {
		t.Fatalf("empty: %q %v", got, err)
	}
	got, err = ExpandLevel2('#', "undef", map[string]string{"other": "1"})
	if err != nil || got != "" {
		t.Fatalf("undef: %q %v", got, err)
	}
	got, err = ExpandLevel2('#', "v", map[string]string{"v": "a%2Fb%zz%"})
	if err != nil || got != "#a%2Fb%25zz%25" {
		t.Fatalf("pct: %q %v", got, err)
	}
}

func TestExpandLevel2Errors(t *testing.T) {
	if _, err := ExpandLevel2('.', "v", nil); err == nil {
		t.Fatal("expected operator error")
	}
	if _, err := ExpandLevel2('+', "", nil); err == nil {
		t.Fatal("expected empty name error")
	}
	for _, name := range []string{",", "a,b", "var*", "v:1", "a b", "{x", "x}"} {
		if _, err := ExpandLevel2('+', name, nil); err == nil {
			t.Fatalf("expected invalid name %q", name)
		}
	}
	got, err := ExpandLevel2('#', "a.b", map[string]string{"a.b": "x y"})
	if err != nil || got != "#x%20y" {
		t.Fatalf("dotted: %q %v", got, err)
	}
}
