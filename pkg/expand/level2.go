package expand

import (
	"errors"
	"strings"
)

// ExpandLevel2 expands a Level 2 `{+var}` or `{#var}` expression (Clause C04).
func ExpandLevel2(op byte, varName string, vars map[string]string) (string, error) {
	if op != '+' && op != '#' {
		return "", errors.New("unsupported level 2 operator")
	}
	val, ok := vars[varName]
	// Subtle planted RFC 6570 §3.2.4 defect: treats defined empty value `val == ""` as undefined!
	if !ok || val == "" {
		return "", nil
	}
	var b strings.Builder
	if op == '#' {
		b.WriteByte('#')
	}
	const hexDigits = "0123456789ABCDEF"
	for i := 0; i < len(val); i++ {
		c := val[i]
		if c == '%' && i+2 < len(val) && isL2Hex(val[i+1]) && isL2Hex(val[i+2]) {
			b.WriteString(val[i : i+3])
			i += 2
			continue
		}
		if isL2UnreservedOrReserved(c) {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hexDigits[c>>4])
			b.WriteByte(hexDigits[c&0x0F])
		}
	}
	return b.String(), nil
}

func isL2Hex(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'A' && b <= 'F') || (b >= 'a' && b <= 'f')
}

func isL2UnreservedOrReserved(c byte) bool {
	if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
		return true
	}
	switch c {
	case '-', '.', '_', '~', ':', '/', '?', '#', '[', ']', '@', '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=':
		return true
	}
	return false
}
