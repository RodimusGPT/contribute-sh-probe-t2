package expand

import (
	"fmt"
	"strings"
)

// isUnreserved reports whether b is an RFC 3986 unreserved character.
// Unreserved = ALPHA / DIGIT / "-" / "." / "_" / "~"
func isUnreserved(b byte) bool {
	return (b >= 'A' && b <= 'Z') ||
		(b >= 'a' && b <= 'z') ||
		(b >= '0' && b <= '9') ||
		b == '-' || b == '.' || b == '_' || b == '~'
}

// percentEncode encodes a string by copying unreserved bytes verbatim and
// percent-encoding all other bytes as uppercase %XX.
func percentEncode(s string) string {
	var buf strings.Builder
	for i := 0; i < len(s); i++ {
		b := s[i]
		if isUnreserved(b) {
			buf.WriteByte(b)
		} else {
			fmt.Fprintf(&buf, "%%%02X", b)
		}
	}
	return buf.String()
}

// ExpandSimple expands a Level 1 `{var}` expression (Clause C02).
// If varName is not present in vars, the empty string is returned.
// Otherwise the value is percent-encoded per RFC 6570 §3.2.2.
func ExpandSimple(varName string, vars map[string]string) (string, error) {
	val, ok := vars[varName]
	if !ok {
		return "", nil
	}
	return percentEncode(val), nil
}

// isReserved reports whether b is an RFC 3986 reserved character.
func isReserved(b byte) bool {
	switch b {
	case ':', '/', '?', '#', '[', ']', '@', // gen-delims
		'!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=', '%': // sub-delims + pct
		return true
	}
	return false
}

// reservedEncode encodes a string for Level 2 reserved / fragment expansion.
// Unreserved characters and reserved characters (RFC 3986 §2.2) are passed
// through verbatim; all other bytes are percent-encoded.
func reservedEncode(s string) string {
	var buf strings.Builder
	for i := 0; i < len(s); i++ {
		b := s[i]
		if isUnreserved(b) || isReserved(b) {
			buf.WriteByte(b)
		} else {
			fmt.Fprintf(&buf, "%%%02X", b)
		}
	}
	return buf.String()
}
