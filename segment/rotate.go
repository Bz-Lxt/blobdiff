package segment

import "fmt"

// Name returns the canonical chunk file name for a strong content address. The
// two-level shard (first two hex characters) keeps a single flat directory from
// growing so large that listing it becomes a bottleneck.
func Name(strong string) string {
	if len(strong) < 2 {
		return "x0/" + strong
	}
	return strong[:2] + "/" + strong
}

// ShardDir returns the shard directory name for a strong address.
func ShardDir(strong string) string {
	if len(strong) < 2 {
		return "x0"
	}
	return strong[:2]
}

// ShouldRotate reports whether a file of size bytes should roll over given a
// limit. A non-positive limit is treated as one megabyte.
func ShouldRotate(size, limit int) bool {
	if limit <= 0 {
		limit = 1 << 20
	}
	return size >= limit
}

// HumanSize renders n as a short suffix form for the ops page.
func HumanSize(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.2fGB", float64(n)/float64(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.2fMB", float64(n)/float64(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.2fKB", float64(n)/float64(1<<10))
	default:
		return fmt.Sprintf("%dB", n)
	}
}
