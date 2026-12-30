package expand

import (
	"strings"
	"testing"
)

func TestExpandLiteral_Empty(t *testing.T) {
	if got := ExpandLiteral(""); got != "" {
		t.Fatalf("ExpandLiteral(\"\") = %q, want empty", got)
	}
}

func TestExpandLiteral_PreservesUnreserved(t *testing.T) {
	in := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~"
	if got := ExpandLiteral(in); got != in {
		t.Fatalf("ExpandLiteral(%q) = %q, want %q", in, got, in)
	}
}

func TestExpandLiteral_PreservesReserved(t *testing.T) {
	in := ":/?#[]@!$&'()*+,;="
	if got := ExpandLiteral(in); got != in {
		t.Fatalf("ExpandLiteral(%q) = %q, want %q", in, got, in)
	}
}

func TestExpandLiteral_PreservesValidPercentTriplets(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "upper hex", in: "x%20y", want: "x%20y"},
		{name: "lower hex", in: "x%2fz", want: "x%2fz"},
		{name: "mixed hex", in: "%Aa%Bc%0f", want: "%Aa%Bc%0f"},
		{name: "adjacent triplets", in: "%41%42%43", want: "%41%42%43"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExpandLiteral(tt.in); got != tt.want {
				t.Fatalf("ExpandLiteral(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestExpandLiteral_EncodesLoneAndInvalidPercent(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "lone percent", in: "%", want: "%25"},
		{name: "percent then one byte", in: "%2", want: "%252"},
		{name: "invalid second nibble", in: "%2G", want: "%252G"},
		{name: "invalid first nibble", in: "%G2", want: "%25G2"},
		{name: "both invalid", in: "%GG", want: "%25GG"},
		{name: "public case", in: "x%y%2Gz", want: "x%25y%252Gz"},
		{name: "followed by space", in: "% ", want: "%25%20"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExpandLiteral(tt.in); got != tt.want {
				t.Fatalf("ExpandLiteral(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestExpandLiteral_EncodesSpaceAndUTF8Bytes(t *testing.T) {
	in := "caf é"
	want := "caf%20%C3%A9"
	if got := ExpandLiteral(in); got != want {
		t.Fatalf("ExpandLiteral(%q) = %q, want %q", in, got, want)
	}
}

func TestExpandLiteral_EncodesControlAndDELBytes(t *testing.T) {
	in := string([]byte{0x00, 0x1F, 0x7F})
	want := "%00%1F%7F"
	if got := ExpandLiteral(in); got != want {
		t.Fatalf("ExpandLiteral(control) = %q, want %q", got, want)
	}
}

func TestExpandLiteral_EncodesMiscASCIIBytesNotAllowed(t *testing.T) {
	in := " \"%<>\\^`{|}"
	want := "%20%22%25%3C%3E%5C%5E%60%7B%7C%7D"
	if got := ExpandLiteral(in); got != want {
		t.Fatalf("ExpandLiteral(%q) = %q, want %q", in, got, want)
	}
}

func TestExpandLiteral_EncodesAllHighBytesUppercase(t *testing.T) {
	bytes := make([]byte, 128)
	for i := range bytes {
		bytes[i] = byte(0x80 + i)
	}
	in := string(bytes)

	var want strings.Builder
	want.Grow(len(bytes) * 3)
	for _, b := range bytes {
		want.WriteByte('%')
		want.WriteByte(upperHex[b>>4])
		want.WriteByte(upperHex[b&0x0F])
	}

	if got := ExpandLiteral(in); got != want.String() {
		t.Fatalf("ExpandLiteral(high-bytes) mismatch\ngot:  %q\nwant: %q", got, want.String())
	}
}

func TestIsHexDigit(t *testing.T) {
	for _, b := range []byte{'0', '9', 'A', 'F', 'a', 'f'} {
		if !isHexDigit(b) {
			t.Fatalf("isHexDigit(%q) = false, want true", b)
		}
	}
	for _, b := range []byte{'/', ':', '@', 'G', '`', 'g'} {
		if isHexDigit(b) {
			t.Fatalf("isHexDigit(%q) = true, want false", b)
		}
	}
}

func TestIsLiteralAllowed(t *testing.T) {
	allowed := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~:/?#[]@!$&'()*+,;="
	for i := 0; i < len(allowed); i++ {
		if !isLiteralAllowed(allowed[i]) {
			t.Fatalf("isLiteralAllowed(%q) = false, want true", allowed[i])
		}
	}

	notAllowed := []byte{' ', '%', '"', '<', '>', '\\', '^', '`', '{', '|', '}', 0x7F}
	for _, b := range notAllowed {
		if isLiteralAllowed(b) {
			t.Fatalf("isLiteralAllowed(%q) = true, want false", b)
		}
	}
}

func TestWritePercentEncodedByte(t *testing.T) {
	var out strings.Builder
	writePercentEncodedByte(&out, 0x00)
	writePercentEncodedByte(&out, 0x2f)
	writePercentEncodedByte(&out, 0xff)
	if got, want := out.String(), "%00%2F%FF"; got != want {
		t.Fatalf("writePercentEncodedByte() output = %q, want %q", got, want)
	}
}
