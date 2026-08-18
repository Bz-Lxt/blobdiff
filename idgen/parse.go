package idgen

import (
	"strings"

	"github.com/Bz-Lxt/blobdiff/digest"
)

// IsHex reports whether id is a non-empty lowercase hex string. The content
// addresses produced by Next and Named always satisfy this; a caller can use
// it to reject foreign identifiers before they reach the catalog.
func IsHex(id string) bool {
	if id == "" {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// NormalizeID trims surrounding whitespace and lowercases an identifier so that
// addresses read from JSON, query strings or URLs compare equal to the
// canonical form stored on disk.
func NormalizeID(id string) string {
	return strings.ToLower(strings.TrimSpace(id))
}

// ValidateID reports whether id is a well-formed content address: non-empty,
// even length, lowercase hex. It is the guard the HTTP layer uses before the
// engine spends a catalog probe on a malformed query.
func ValidateID(id string) bool {
	id = NormalizeID(id)
	if !IsHex(id) {
		return false
	}
	return len(id)%2 == 0
}

// Prefix returns the first two characters of id, the shard directory name the
// content-addressed tree uses. A short id falls back to the special "x0" shard
// so a malformed address does not crash the lookup.
func Prefix(id string) string {
	id = NormalizeID(id)
	if len(id) < 2 {
		return "x0"
	}
	return id[:2]
}

// Suffix returns the last n characters of id, the tail used for display in
// tables where the head alone is ambiguous.
func Suffix(id string, n int) string {
	id = NormalizeID(id)
	if n <= 0 {
		n = 8
	}
	if len(id) <= n {
		return id
	}
	return id[len(id)-n:]
}

// Distance returns a coarse similarity proxy between two hex identifiers: the
// count of positions where the two strings differ. The comparison stops at the
// shorter length so a short and a long address still produce a finite score.
// It is not a cryptographic distance; it is a display heuristic for "are these
// two addresses likely the same block with a typo".
func Distance(a, b string) int {
	a = NormalizeID(a)
	b = NormalizeID(b)
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	d := 0
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			d++
		}
	}
	return d + abs(len(a)-len(b))
}

// CommonPrefix returns the length of the shared prefix of a and b.
func CommonPrefix(a, b string) int {
	a = NormalizeID(a)
	b = NormalizeID(b)
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}

// FilterValid returns the identifiers from ids that pass ValidateID.
func FilterValid(ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if ValidateID(id) {
			out = append(out, NormalizeID(id))
		}
	}
	return out
}

// Dedup returns ids with duplicates removed, preserving first-seen order.
func Dedup(ids []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		k := NormalizeID(id)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
	}
	return out
}

// Index returns the first index of target in ids using normalized comparison,
// or -1 when absent.
func Index(ids []string, target string) int {
	target = NormalizeID(target)
	for i, id := range ids {
		if NormalizeID(id) == target {
			return i
		}
	}
	return -1
}

// Contains reports whether target is present in ids.
func Contains(ids []string, target string) bool { return Index(ids, target) >= 0 }

// Partition splits ids into (valid, invalid) using ValidateID.
func Partition(ids []string) ([]string, []string) {
	valid := make([]string, 0, len(ids))
	invalid := make([]string, 0)
	for _, id := range ids {
		if ValidateID(id) {
			valid = append(valid, NormalizeID(id))
		} else {
			invalid = append(invalid, id)
		}
	}
	return valid, invalid
}

// JoinWith joins ids with sep, dropping empties.
func JoinWith(ids []string, sep string) string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" {
			out = append(out, id)
		}
	}
	return strings.Join(out, sep)
}

// FoldSet returns the set of distinct digests produced by folding each id with
// digest.SumString, used to detect whether two normalized ids hash to the same
// content address (a strong signal of duplication).
func FoldSet(ids []string) map[string]bool {
	out := map[string]bool{}
	for _, id := range ids {
		out[digest.SumString(id)] = true
	}
	return out
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
