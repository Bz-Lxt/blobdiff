package cursor

import "github.com/Bz-Lxt/blobdiff/types"

// Group buckets chunks by a key function, the shape the detail view uses to
// collapse a long manifest into per-size or per-weak sections.
func Group(chunks []types.Chunk, key func(types.Chunk) string) map[string][]types.Chunk {
	out := map[string][]types.Chunk{}
	for _, c := range chunks {
		k := key(c)
		out[k] = append(out[k], c)
	}
	return out
}

// GroupBySize buckets chunks by their byte size.
func GroupBySize(chunks []types.Chunk) map[int][]types.Chunk {
	out := map[int][]types.Chunk{}
	for _, c := range chunks {
		out[c.Size] = append(out[c.Size], c)
	}
	return out
}

// Histogram returns a count of chunks per size bucket.
func Histogram(chunks []types.Chunk) map[int]int {
	out := map[int]int{}
	for _, c := range chunks {
		out[c.Size]++
	}
	return out
}

// MaxSize returns the largest chunk size, or zero when empty.
func MaxSize(chunks []types.Chunk) int {
	m := 0
	for _, c := range chunks {
		if c.Size > m {
			m = c.Size
		}
	}
	return m
}

// MinSize returns the smallest non-zero chunk size, or zero when empty.
func MinSize(chunks []types.Chunk) int {
	m := 0
	for _, c := range chunks {
		if c.Size == 0 {
			continue
		}
		if m == 0 || c.Size < m {
			m = c.Size
		}
	}
	return m
}

// TotalSize returns the sum of every chunk size.
func TotalSize(chunks []types.Chunk) int64 {
	var n int64
	for _, c := range chunks {
		n += int64(c.Size)
	}
	return n
}

// DistinctStrongs returns the count of unique strong addresses in the slice.
func DistinctStrongs(chunks []types.Chunk) int {
	seen := map[string]bool{}
	for _, c := range chunks {
		if c.Strong != "" {
			seen[c.Strong] = true
		}
	}
	return len(seen)
}

// DuplicationRatio returns the fraction of chunks that share a strong address
// with at least one other chunk. A ratio of zero means every block is unique.
func DuplicationRatio(chunks []types.Chunk) float64 {
	if len(chunks) == 0 {
		return 0
	}
	seen := map[string]int{}
	for _, c := range chunks {
		if c.Strong != "" {
			seen[c.Strong]++
		}
	}
	dups := 0
	for _, n := range seen {
		if n > 1 {
			dups += n
		}
	}
	return float64(dups) / float64(len(chunks))
}
