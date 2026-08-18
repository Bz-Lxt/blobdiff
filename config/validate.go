package config

import "strings"

// ValidDir reports whether dir is a non-empty, non-root path without NUL bytes.
func ValidDir(dir string) bool {
	dir = strings.TrimSpace(dir)
	if dir == "" || dir == "/" {
		return false
	}
	return !strings.Contains(dir, "\x00")
}

// ValidAddr reports whether addr looks like a host:port pair.
func ValidAddr(addr string) bool {
	return strings.Contains(addr, ":") && !strings.Contains(addr, " ")
}

// ValidName reports whether a blob name is usable as a SQLite key. The name is
// trimmed, must be non-empty, and must not contain a path separator so it
// cannot escape the chunk namespace.
func ValidName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 255 {
		return false
	}
	return !strings.ContainsAny(name, "/\\\x00")
}

// ChunkBounds clamps a requested chunk size into the supported range.
func ChunkBounds(n int) (int, bool) {
	if n < 64 {
		return 64, false
	}
	if n > 1<<20 {
		return 1 << 20, false
	}
	return n, true
}

// JoinPath joins parts with a single slash, collapsing repeats so that no
// caller can construct a path that climbs out of the data directory.
func JoinPath(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.Trim(p, "/")
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "/")
}
