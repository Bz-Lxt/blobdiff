package digest

import "strings"

// NormalizeID canonicalizes a raw identifier into lowercase hex, dropping any
// character that is not a digit or lowercase hex letter. It is applied to user
// input before it is used as a content address so cosmetic separators cannot
// produce two keys for the same block.
func NormalizeID(raw string) string {
	raw = strings.TrimSpace(strings.ToLower(raw))
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') {
			out = append(out, c)
		}
	}
	return string(out)
}

// PadHex left-pads s with zeros to width n. Used when a caller stores a
// fixed-width hex column but receives variable-width input.
func PadHex(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return strings.Repeat("0", n-len(s)) + s
}

// TruncateID shortens a digest for display without losing the prefix that lets
// a human eyeball two rows for equality.
func TruncateID(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// SplitChunks divides a flat hex stream into fixed-width chunks. It is used by
// the codec layer when packing several short addresses into one field.
func SplitChunks(s string, width int) []string {
	s = strings.TrimSpace(s)
	if width <= 0 {
		width = 8
	}
	out := make([]string, 0, (len(s)+width-1)/width)
	for i := 0; i < len(s); i += width {
		j := i + width
		if j > len(s) {
			j = len(s)
		}
		out = append(out, s[i:j])
	}
	return out
}

// JoinChunks inverts SplitChunks with a separator.
func JoinChunks(parts []string, sep string) string {
	return strings.Join(parts, sep)
}
