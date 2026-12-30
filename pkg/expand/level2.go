package expand

import (
	"fmt"
	"strings"
)

const hexUpper = "0123456789ABCDEF"

// ExpandLevel2 expands a Level 2 {+var} or {#var} expression (RFC 6570 §3.2.3–§3.2.4).
func ExpandLevel2(op byte, varName string, vars map[string]string) (string, error) {
	if op != '+' && op != '#' {
		return "", fmt.Errorf("invalid level 2 operator %q", op)
	}
	if err := validateLevel2Name(varName); err != nil {
		return "", err
	}
	val, ok := vars[varName]
	if !ok {
		return "", nil
	}
	encoded := encodeAllowReserved(val)
	if op == '#' {
		return "#" + encoded, nil
	}
	return encoded, nil
}

func validateLevel2Name(name string) error {
	if name == "" {
		return fmt.Errorf("empty variable name")
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c == ',' || c == '*' || c == ':' || c == '{' || c == '}' || c <= ' ' {
			return fmt.Errorf("invalid variable name %q", name)
		}
	}
	return nil
}

func encodeAllowReserved(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]) {
			b.WriteByte('%')
			b.WriteByte(s[i+1])
			b.WriteByte(s[i+2])
			i += 3
			continue
		}
		c := s[i]
		if c != '%' && allowReserved(c) {
			b.WriteByte(c)
			i++
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hexUpper[c>>4])
		b.WriteByte(hexUpper[c&0x0F])
		i++
	}
	return b.String()
}

func allowReserved(c byte) bool {
	if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
		return true
	}
	switch c {
	case '-', '.', '_', '~',
		':', '/', '?', '#', '[', ']', '@',
		'!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=':
		return true
	}
	return false
}

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'F') || (c >= 'a' && c <= 'f')
}
