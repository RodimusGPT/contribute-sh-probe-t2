package expand

import "testing"

func TestValidateBasicPublic(t *testing.T) {
	valid := []string{"http://example.com/{var}", "{+path}", "{#frag}"}
	for _, tpl := range valid {
		if err := ValidateTemplate(tpl); err != nil {
			t.Fatalf("ValidateTemplate(%q) unexpected error: %v", tpl, err)
		}
	}
	invalid := []string{"{var", "var}", "{}", "{/path}", "{var:3}", "{a,b}"}
	for _, tpl := range invalid {
		if err := ValidateTemplate(tpl); err == nil {
			t.Fatalf("ValidateTemplate(%q) expected error, got nil", tpl)
		}
	}
}
