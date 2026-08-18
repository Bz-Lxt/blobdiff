package digest

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// Encode renders raw bytes as lowercase hex, the canonical on-disk form for a
// content address.
func Encode(b []byte) string { return hex.EncodeToString(b) }

// Decode parses a hex string back into bytes. It trims surrounding whitespace
// and lowercases before decoding so that addresses read from JSON or query
// strings survive minor formatting drift.
func Decode(s string) ([]byte, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("odd hex length")
	}
	return hex.DecodeString(s)
}

// Short truncates s to its first n characters for compact display.
func Short(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// EqualFold reports whether two hex strings are equal ignoring case and
// surrounding whitespace.
func EqualFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// IsValid reports whether s is a well-formed hex string of the expected length.
// A zero expected length only checks the character set.
func IsValid(s string, expect int) bool {
	s = strings.TrimSpace(s)
	if expect > 0 && len(s) != expect {
		return false
	}
	if len(s)%2 != 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// PadRight extends s with zeros until it reaches n characters. Chunk addresses
// shorter than the expected width are right-padded so two distinct encodings of
// the same digest compare equal after normalization.
func PadRight(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat("0", n-len(s))
}
