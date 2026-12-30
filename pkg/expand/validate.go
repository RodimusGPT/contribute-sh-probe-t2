package expand

import (
	"fmt"
	"strings"
)

// ValidateTemplate strictly validates RFC 6570 Level 1 / Level 2 template syntax (Clause C05).
func ValidateTemplate(template string) error {
	i := 0
	n := len(template)
	for i < n {
		switch template[i] {
		case '}':
			return fmt.Errorf("unexpected '}' at position %d", i)
		case '{':
			close := strings.IndexByte(template[i+1:], '}')
			if close < 0 {
				return fmt.Errorf("unclosed '{' at position %d", i)
			}
			expr := template[i+1 : i+1+close]
			if err := c05ValidateExpr(expr, i); err != nil {
				return err
			}
			i = i + 1 + close + 1
			continue
		}
		i++
	}
	return nil
}

const c05UnsupportedOps = "./;?&=,!@|"

func c05ValidateExpr(expr string, pos int) error {
	if len(expr) == 0 {
		return fmt.Errorf("empty expression at position %d", pos)
	}
	// Check for nested '{'
	if strings.ContainsRune(expr, '{') {
		return fmt.Errorf("nested '{' in expression at position %d", pos)
	}
	// Determine operator
	varPart := expr
	if strings.ContainsRune(c05UnsupportedOps, rune(expr[0])) {
		return fmt.Errorf("unsupported operator %q in expression at position %d", expr[0], pos)
	}
	if expr[0] == '+' || expr[0] == '#' {
		varPart = expr[1:]
		if len(varPart) == 0 {
			return fmt.Errorf("empty variable list in expression at position %d", pos)
		}
	}
	// Reject comma-separated lists (Level 3)
	if strings.ContainsRune(varPart, ',') {
		return fmt.Errorf("comma-separated variable list (Level 3) not supported at position %d", pos)
	}
	// Validate single varname (with possible modifier)
	return c05ValidateVarname(varPart, pos)
}

func c05ValidateVarname(name string, pos int) error {
	if len(name) == 0 {
		return fmt.Errorf("empty variable name at position %d", pos)
	}
	// Check explode modifier (Level 4)
	if name[len(name)-1] == '*' {
		return fmt.Errorf("explode modifier '*' (Level 4) not supported at position %d", pos)
	}
	// Check prefix modifier (Level 4): varname:digits
	if idx := strings.IndexByte(name, ':'); idx >= 0 {
		return fmt.Errorf("prefix modifier ':' (Level 4) not supported at position %d", pos)
	}
	// Validate dot-separated segments
	if strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".") || strings.Contains(name, "..") {
		return fmt.Errorf("invalid variable name %q at position %d", name, pos)
	}
	for _, seg := range strings.Split(name, ".") {
		if err := c05ValidateSegment(seg, name, pos); err != nil {
			return err
		}
	}
	return nil
}

func c05ValidateSegment(seg, name string, pos int) error {
	if len(seg) == 0 {
		return fmt.Errorf("invalid variable name %q at position %d", name, pos)
	}
	for j := 0; j < len(seg); j++ {
		c := seg[j]
		if c05IsAlnum(c) || c == '_' {
			continue
		}
		if c == '%' {
			if j+2 >= len(seg) || !c05IsHex(seg[j+1]) || !c05IsHex(seg[j+2]) {
				return fmt.Errorf("invalid percent-encoding in variable name %q at position %d", name, pos)
			}
			j += 2
			continue
		}
		return fmt.Errorf("invalid character %q in variable name %q at position %d", c, name, pos)
	}
	return nil
}

func c05IsAlnum(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}

func c05IsHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'F') || (c >= 'a' && c <= 'f')
}
