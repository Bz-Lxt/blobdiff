package textutil

import "strings"

// Pad pads s on the right with c until it reaches width n.
func Pad(s string, c byte, n int) string {
	if len(s) >= n {
		return s
	}
	pad := make([]byte, n-len(s))
	for i := range pad {
		pad[i] = c
	}
	return s + string(pad)
}

// Center pads s symmetrically so that it is width n.
func Center(s string, n int) string {
	if len(s) >= n {
		return s
	}
	total := n - len(s)
	left := total / 2
	right := total - left
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
}

// Truncate ends s with ellipsis when it is longer than n characters.
func Truncate(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	if n <= 3 {
		return s[:n]
	}
	return s[:n-3] + "..."
}

// SnakeCase converts CamelCase or kebab-case identifiers into snake_case.
func SnakeCase(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == ' ' || c == '-':
			b.WriteByte('_')
		case c >= 'A' && c <= 'Z':
			if i > 0 && s[i-1] != '_' {
				b.WriteByte('_')
			}
			b.WriteByte(c + 32)
		default:
			b.WriteByte(c)
		}
	}
	return strings.ToLower(b.String())
}

// FirstLine returns the portion of s up to the first newline.
func FirstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
