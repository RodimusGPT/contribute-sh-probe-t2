package expand

import (
	"strings"
	"testing"
)

func TestValidateTemplate_valid(t *testing.T) {
	cases := []string{
		"hello",
		"{var}",
		"{+var}",
		"{#var}",
		"http://example.com/{path}",
		"{a.b.c}",
		"{var%20name}",
		"{_under}",
		"{A1}",
		"no braces at all",
		"literal % bare ok",
		"utf8 \u00e9 ok",
		"{+path}/{#frag}",
		"{foo}{bar}",
	}
	for _, tmpl := range cases {
		if err := ValidateTemplate(tmpl); err != nil {
			t.Errorf("ValidateTemplate(%q) unexpected error: %v", tmpl, err)
		}
	}
}

func TestValidateTemplate_invalid(t *testing.T) {
	cases := []struct {
		in  string
		msg string
	}{
		{"{var", "unclosed"},
		{"var}", "stray"},
		{"{}", "empty expression"},
		{"{+}", "operator without variable"},
		{"{#}", "operator without variable"},
		{"{.ext}", "unsupported"},
		{"{/path}", "unsupported"},
		{"{;params}", "unsupported"},
		{"{?x}", "unsupported"},
		{"{&y}", "unsupported"},
		{"{=x}", "unsupported"},
		{"{,x}", "unsupported"},
		{"{!x}", "unsupported"},
		{"{@x}", "unsupported"},
		{"{|x}", "unsupported"},
		{"{a,b}", "comma"},
		{"{var:3}", "prefix"},
		{"{var*}", "explode"},
		{"{bad-name}", "invalid character"},
		{"{.var}", "unsupported"},
		{"{a..b}", "empty segment"},
		{"{.a}", "unsupported"},
		{"{a.}", "trailing dot"},
		{"{%GG}", "invalid percent"},
		{"{%1}", "invalid percent"},
		{"{%}", "invalid percent"},
		{"{{x}", "nested"},
		{"{a{b}}", "nested"},
	}
	for _, tc := range cases {
		err := ValidateTemplate(tc.in)
		if err == nil {
			t.Errorf("ValidateTemplate(%q) expected error containing %q, got nil", tc.in, tc.msg)
			continue
		}
		if !strings.Contains(err.Error(), tc.msg) {
			t.Errorf("ValidateTemplate(%q) error %q does not contain %q", tc.in, err.Error(), tc.msg)
		}
	}
}

func TestC05IsHex(t *testing.T) {
	for _, b := range []byte("0123456789ABCDEFabcdef") {
		if !c05IsHex(b) {
			t.Errorf("c05IsHex(%q) = false, want true", b)
		}
	}
	for _, b := range []byte("GHgXyz !-") {
		if c05IsHex(b) {
			t.Errorf("c05IsHex(%q) = true, want false", b)
		}
	}
}

func TestC05ValidateVarName_edge(t *testing.T) {
	if err := c05ValidateVarName(""); err == nil {
		t.Error("expected error for empty varname")
	}
	if err := c05ValidateVarName("a%2Fb"); err != nil {
		t.Errorf("unexpected error for valid pct-encoded: %v", err)
	}
	if err := c05ValidateVarName("a%2"); err == nil {
		t.Error("expected error for truncated pct-encoding")
	}
}
