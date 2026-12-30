package expand

import "testing"

func TestValidateTemplate_valid(t *testing.T) {
	valid := []string{
		"",
		"hello",
		"hello world",
		"/users/{id}",
		"{var}",
		"{+var}",
		"{#var}",
		"{_var}",
		"{var1}",
		"{a.b}",
		"{a.b.c}",
		"{v%2F}",
		"literal%text",
		"100% done",
		"/path/{x}/end",
		"{+path}/here",
		"{#frag}",
	}
	for _, tmpl := range valid {
		if err := ValidateTemplate(tmpl); err != nil {
			t.Errorf("ValidateTemplate(%q) unexpected error: %v", tmpl, err)
		}
	}
}

func TestValidateTemplate_invalid(t *testing.T) {
	invalid := []struct {
		in  string
		msg string
	}{
		{"{var", "unclosed"},
		{"var}", "unexpected"},
		{"{}", "empty expression"},
		{"{+}", "empty variable"},
		{"{#}", "empty variable"},
		{"{a,b}", "comma"},
		{"{+a,b}", "comma"},
		{"{/path}", "unsupported"},
		{"{.ext}", "unsupported"},
		{"{;x}", "unsupported"},
		{"{?x}", "unsupported"},
		{"{&x}", "unsupported"},
		{"{=x}", "unsupported"},
		{"{,x}", "unsupported"},
		{"{!x}", "unsupported"},
		{"{@x}", "unsupported"},
		{"{|x}", "unsupported"},
		{"{var:3}", "prefix modifier"},
		{"{var*}", "explode modifier"},
		{"{bad-name}", "invalid character"},
		{"{.var}", "unsupported"},
		{"{a..b}", "invalid variable"},
		{"{.a}", "unsupported"},
		{"{a.}", "invalid variable"},
		{"{v%GG}", "invalid percent"},
		{"{v%2}", "invalid percent"},
		{"{v%}", "invalid percent"},
		{"{{x}", "nested"},
		{"{a{b}}", "nested"},
	}
	for _, tc := range invalid {
		err := ValidateTemplate(tc.in)
		if err == nil {
			t.Errorf("ValidateTemplate(%q) expected error containing %q, got nil", tc.in, tc.msg)
		}
	}
}

func TestC05Helpers(t *testing.T) {
	if !c05IsAlnum('a') || !c05IsAlnum('Z') || !c05IsAlnum('5') {
		t.Error("c05IsAlnum failed for valid chars")
	}
	if c05IsAlnum('-') || c05IsAlnum('_') {
		t.Error("c05IsAlnum should return false for non-alnum")
	}
	if !c05IsHex('0') || !c05IsHex('F') || !c05IsHex('a') {
		t.Error("c05IsHex failed for valid hex chars")
	}
	if c05IsHex('G') || c05IsHex('g') || c05IsHex('-') {
		t.Error("c05IsHex should return false for non-hex")
	}
}
