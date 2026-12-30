package expand

import (
	"testing"
)

func TestIsUnreserved(t *testing.T) {
	unreserved := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~"
	for i := 0; i < len(unreserved); i++ {
		if !isUnreserved(unreserved[i]) {
			t.Errorf("expected %q to be unreserved", unreserved[i])
		}
	}
	reservedChars := "/:?#[]@!$&'()*+,;=%"
	for i := 0; i < len(reservedChars); i++ {
		if isUnreserved(reservedChars[i]) {
			t.Errorf("expected %q to NOT be unreserved", reservedChars[i])
		}
	}
	if isUnreserved(' ') {
		t.Error("space should not be unreserved")
	}
	if isUnreserved(0x80) {
		t.Error("high byte should not be unreserved")
	}
}

func TestIsReserved(t *testing.T) {
	reservedChars := []byte{':', '/', '?', '#', '[', ']', '@', '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=', '%'}
	for _, b := range reservedChars {
		if !isReserved(b) {
			t.Errorf("expected %q to be reserved", b)
		}
	}
	if isReserved('a') {
		t.Error("'a' should not be reserved")
	}
	if isReserved(' ') {
		t.Error("space should not be reserved")
	}
	if isReserved(0x80) {
		t.Error("high byte should not be reserved")
	}
}

func TestPercentEncode(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hello", "hello"},
		{"hello world", "hello%20world"},
		{"/foo/bar", "%2Ffoo%2Fbar"},
		{"caf\xC3\xA9", "caf%C3%A9"},
		{"", ""},
		{"hello%world", "hello%25world"},
		{"A-Z_0.9~", "A-Z_0.9~"},
		{"hello world/path?x=1&y=2", "hello%20world%2Fpath%3Fx%3D1%26y%3D2"},
		{"\x00", "%00"},
		{"\xFF", "%FF"},
	}
	for _, tc := range tests {
		got := percentEncode(tc.input)
		if got != tc.want {
			t.Errorf("percentEncode(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestExpandSimple(t *testing.T) {
	tests := []struct {
		varName string
		vars    map[string]string
		want    string
		wantErr bool
	}{
		{"name", map[string]string{"name": "hello"}, "hello", false},
		{"q", map[string]string{"q": "hello world"}, "hello%20world", false},
		{"path", map[string]string{"path": "/foo/bar"}, "%2Ffoo%2Fbar", false},
		{"word", map[string]string{"word": "caf\xC3\xA9"}, "caf%C3%A9", false},
		{"undef", map[string]string{}, "", false},
		{"undef", nil, "", false},
		{"q", map[string]string{"q": "hello world/path?x=1&y=2"}, "hello%20world%2Fpath%3Fx%3D1%26y%3D2", false},
		{"empty", map[string]string{"empty": ""}, "", false},
		{"pct", map[string]string{"pct": "50%"}, "50%25", false},
		{"all", map[string]string{"all": "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~"}, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~", false},
	}
	for _, tc := range tests {
		got, err := ExpandSimple(tc.varName, tc.vars)
		if (err != nil) != tc.wantErr {
			t.Errorf("ExpandSimple(%q, ...) error = %v, wantErr %v", tc.varName, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("ExpandSimple(%q, ...) = %q, want %q", tc.varName, got, tc.want)
		}
	}
}

func TestReservedEncode(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hello", "hello"},
		{"/foo/bar", "/foo/bar"},
		{"hello world", "hello%20world"},
		{"http://example.com/path?q=1&r=2", "http://example.com/path?q=1&r=2"},
		{"", ""},
		{"caf\xC3\xA9", "caf%C3%A9"},
		{"a b", "a%20b"},
		{"!$&'()*+,;=:@/?#[]%", "!$&'()*+,;=:@/?#[]%"},
	}
	for _, tc := range tests {
		got := reservedEncode(tc.input)
		if got != tc.want {
			t.Errorf("reservedEncode(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
