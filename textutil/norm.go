package textutil

import "strings"

// Clip trims s to surrounding whitespace and, if n is positive, truncates to n
// bytes so that a user-provided blob name never exceeds the column width.
func Clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// NonEmpty reports whether s has non-whitespace content.
func NonEmpty(s string) bool { return strings.TrimSpace(s) != "" }

// SplitCSV splits s on commas, trimming each element and dropping empties.
func SplitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// JoinCSV joins items with commas after trimming each.
func JoinCSV(items []string) string {
	clean := make([]string, 0, len(items))
	for _, it := range items {
		it = strings.TrimSpace(it)
		if it != "" {
			clean = append(clean, it)
		}
	}
	return strings.Join(clean, ",")
}

// NormalizeName lowercases and trims a blob name and collapses internal
// whitespace so cosmetic drift cannot produce two rows for one blob.
func NormalizeName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	fields := strings.Fields(s)
	return strings.ToLower(strings.Join(fields, "-"))
}

// Quote wraps s in double quotes, escaping embedded quotes.
func Quote(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}

// PadLeft left-pads s with c until it reaches width n.
func PadLeft(s string, c byte, n int) string {
	if len(s) >= n {
		return s
	}
	pad := make([]byte, n-len(s))
	for i := range pad {
		pad[i] = c
	}
	return string(pad) + s
}
