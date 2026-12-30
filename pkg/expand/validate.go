package expand

import "errors"

// ValidateTemplate strictly validates RFC 6570 Level 1 / Level 2 template syntax (Clause C05).
func ValidateTemplate(template string) error {
	i := 0
	n := len(template)
	for i < n {
		ch := template[i]
		if ch == '}' {
			return errors.New("stray closing brace '}'")
		}
		if ch == '{' {
			// Scan for closing brace, rejecting nested '{' inside expression.
			closeIdx := -1
			for j := i + 1; j < n; j++ {
				if template[j] == '{' {
					return errors.New("nested '{' inside expression")
				}
				if template[j] == '}' {
					closeIdx = j
					break
				}
			}
			if closeIdx < 0 {
				return errors.New("unclosed '{' in template")
			}
			inner := template[i+1 : closeIdx]
			if len(inner) == 0 {
				return errors.New("empty expression '{}'")
			}
			var varName string
			switch inner[0] {
			case '+', '#':
				varName = inner[1:]
				if len(varName) == 0 {
					return errors.New("operator without variable name")
				}
			case '.', '/', ';', '?', '&', '=', ',', '!', '@', '|':
				return errors.New("unsupported Level 3/4 operator")
			default:
				varName = inner
			}
			if err := c05ValidateVarName(varName); err != nil {
				return err
			}
			i = closeIdx + 1
			continue
		}
		i++
	}
	return nil
}

func c05ValidateVarName(name string) error {
	if len(name) == 0 {
		return errors.New("empty variable name")
	}
	segLen := 0
	for i := 0; i < len(name); i++ {
		b := name[i]
		switch {
		case b == ',':
			return errors.New("comma in expression: Level 3 variable list not supported")
		case b == ':':
			return errors.New("prefix modifier ':' not supported (Level 4)")
		case b == '*':
			return errors.New("explode modifier '*' not supported (Level 4)")
		case b == '{' || b == '}':
			return errors.New("invalid brace in variable name")
		case b == '.':
			if segLen == 0 {
				return errors.New("empty segment in variable name")
			}
			segLen = 0
		case b == '%':
			if i+2 >= len(name) || !c05IsHex(name[i+1]) || !c05IsHex(name[i+2]) {
				return errors.New("invalid percent-encoding in variable name")
			}
			i += 2
			segLen++
		case (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_':
			segLen++
		default:
			return errors.New("invalid character in variable name")
		}
	}
	if segLen == 0 {
		return errors.New("trailing dot in variable name")
	}
	return nil
}

func c05IsHex(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'A' && b <= 'F') || (b >= 'a' && b <= 'f')
}
