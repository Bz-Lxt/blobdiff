package idgen

import (
	"strings"

	"github.com/Bz-Lxt/blobdiff/digest"
)

// Short6 returns the first six characters of id, the width used by the ops page
// for inline display.
func Short6(id string) string { return digest.Short(id, 6) }

// Short12 returns the first twelve characters of id.
func Short12(id string) string { return digest.Short(id, 12) }

// Label returns a human-readable hint extracted from a Named identifier prefix
// by splitting the raw form on the label separator. Since the stored id is a
// digest, this only works on identifiers that were not yet folded.
func Label(raw string) string {
	parts := strings.SplitN(raw, "|", 3)
	if len(parts) < 2 {
		return raw
	}
	return parts[1]
}

// Prefixed returns id with prefix joined by a single colon.
func Prefixed(prefix, id string) string {
	if prefix == "" {
		return id
	}
	return prefix + ":" + id
}

// SplitPrefix inverts Prefixed.
func SplitPrefix(s string) (string, string) {
	i := strings.IndexByte(s, ':')
	if i < 0 {
		return "", s
	}
	return s[:i], s[i+1:]
}
