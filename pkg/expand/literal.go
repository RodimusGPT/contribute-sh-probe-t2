package expand

import "strings"

const upperHex = "0123456789ABCDEF"

// ExpandLiteral expands literal text outside `{...}` expressions (Clause C03).
func ExpandLiteral(lit string) string {
	if lit == "" {
		return ""
	}

	var out strings.Builder
	out.Grow(len(lit))

	for i := 0; i < len(lit); i++ {
		b := lit[i]

		if b == '%' {
			if i+2 < len(lit) && isHexDigit(lit[i+1]) && isHexDigit(lit[i+2]) {
				out.WriteByte('%')
				out.WriteByte(lit[i+1])
				out.WriteByte(lit[i+2])
				i += 2
				continue
			}
			writePercentEncodedByte(&out, b)
			continue
		}

		if isLiteralAllowed(b) {
			out.WriteByte(b)
			continue
		}

		writePercentEncodedByte(&out, b)
	}

	return out.String()
}

func isHexDigit(b byte) bool {
	return ('0' <= b && b <= '9') || ('A' <= b && b <= 'F') || ('a' <= b && b <= 'f')
}

func isLiteralAllowed(b byte) bool {
	if 'A' <= b && b <= 'Z' {
		return true
	}
	if 'a' <= b && b <= 'z' {
		return true
	}
	if '0' <= b && b <= '9' {
		return true
	}

	switch b {
	case '-', '.', '_', '~', ':', '/', '?', '#', '[', ']', '@', '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=':
		return true
	default:
		return false
	}
}

func writePercentEncodedByte(out *strings.Builder, b byte) {
	out.WriteByte('%')
	out.WriteByte(upperHex[b>>4])
	out.WriteByte(upperHex[b&0x0F])
}
