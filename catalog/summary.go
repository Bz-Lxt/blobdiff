package catalog

import (
	"sort"

	"github.com/Bz-Lxt/blobdiff/types"
)

// Summary folds a set of blobs into the numbers the list view shows at a
// glance: how many blobs, how many bytes logically and how much of that is
// shared across blobs.
type Summary struct {
	Blobs       int
	Bytes       int64
	Chunks      int
	Distinct    int
	SharedBytes int64
	ByStatus    map[string]int
	Top         []types.Blob
}

// Summarize aggregates blobs and their chunk manifests into a Summary. The
// per-blob chunk slices are consulted only to count distinct content
// addresses and shared bytes, so a caller that already holds the manifests pays
// nothing extra.
func Summarize(blobs []types.Blob, chunksOf func(types.Blob) []types.Chunk) Summary {
	s := Summary{ByStatus: map[string]int{}}
	seen := map[string]int{}
	for _, b := range blobs {
		s.Blobs++
		s.Bytes += b.Bytes
		s.Chunks += b.Chunks
		s.ByStatus[b.Status]++
		for _, c := range chunksOf(b) {
			if c.Strong != "" {
				seen[c.Strong]++
			}
		}
	}
	s.Distinct = len(seen)
	for _, n := range seen {
		if n > 1 {
			// approximate: a shared block counts once toward shared bytes
			s.SharedBytes++
		}
	}
	s.Top = TopByBytes(blobs, 8)
	return s
}

// TopByBytes returns up to n blobs sorted by logical byte size descending. The
// output is a value copy, so the caller can reorder it without touching the
// input slice.
func TopByBytes(blobs []types.Blob, n int) []types.Blob {
	if n <= 0 || len(blobs) == 0 {
		return nil
	}
	tmp := make([]types.Blob, len(blobs))
	copy(tmp, blobs)
	sort.Slice(tmp, func(i, j int) bool {
		if tmp[i].Bytes != tmp[j].Bytes {
			return tmp[i].Bytes > tmp[j].Bytes
		}
		return tmp[i].Name < tmp[j].Name
	})
	if n > len(tmp) {
		n = len(tmp)
	}
	return tmp[:n]
}

// TopByChunks returns up to n blobs sorted by chunk count descending. A blob
// with many small chunks is a candidate for re-chunking at a larger size.
func TopByChunks(blobs []types.Blob, n int) []types.Blob {
	if n <= 0 || len(blobs) == 0 {
		return nil
	}
	tmp := make([]types.Blob, len(blobs))
	copy(tmp, blobs)
	sort.Slice(tmp, func(i, j int) bool {
		if tmp[i].Chunks != tmp[j].Chunks {
			return tmp[i].Chunks > tmp[j].Chunks
		}
		return tmp[i].Name < tmp[j].Name
	})
	if n > len(tmp) {
		n = len(tmp)
	}
	return tmp[:n]
}

// DedupRatio returns the fraction of distinct content addresses that are
// shared across more than one blob. It needs the per-blob distinct address
// sets; a block present in two sets counts once as shared. Zero means no block
// is referenced by more than one blob.
func DedupRatio(blobs []types.Blob, setOf func(types.Blob) map[string]bool) float64 {
	if len(blobs) == 0 {
		return 0
	}
	seen := map[string]int{}
	for _, b := range blobs {
		for addr := range setOf(b) {
			seen[addr]++
		}
	}
	if len(seen) == 0 {
		return 0
	}
	shared := 0
	for _, n := range seen {
		if n > 1 {
			shared++
		}
	}
	return float64(shared) / float64(len(seen))
}

// Stale returns the blobs whose status is stale, the rows the ops page flags
// for reconciliation.
func Stale(blobs []types.Blob) []types.Blob {
	out := make([]types.Blob, 0)
	for _, b := range blobs {
		if b.Status == StatusStale {
			out = append(out, b)
		}
	}
	return out
}

// CountByStatus returns a histogram of blob statuses for the header badges.
func CountByStatus(blobs []types.Blob) map[string]int {
	out := map[string]int{}
	for _, b := range blobs {
		out[b.Status]++
	}
	return out
}

// SelectByStatus returns the blobs whose status matches want. An unknown
// status yields an empty slice rather than everything.
func SelectByStatus(blobs []types.Blob, want string) []types.Blob {
	out := make([]types.Blob, 0)
	for _, b := range blobs {
		if b.Status == want {
			out = append(out, b)
		}
	}
	return out
}

// Names returns the blob names in input order, dropping empties.
func Names(blobs []types.Blob) []string {
	out := make([]string, 0, len(blobs))
	for _, b := range blobs {
		if b.Name != "" {
			out = append(out, b.Name)
		}
	}
	return out
}

// Lookup returns the blob with the given name and a found flag. It is the
// convenience the detail view uses before falling through to the engine.
func Lookup(blobs []types.Blob, name string) (types.Blob, bool) {
	for _, b := range blobs {
		if b.Name == name {
			return b, true
		}
	}
	return types.Blob{}, false
}

// TotalBytes folds every blob's byte total into one number.
func TotalBytes(blobs []types.Blob) int64 {
	var n int64
	for _, b := range blobs {
		n += b.Bytes
	}
	return n
}

// TotalChunks folds every blob's chunk count into one number.
func TotalChunks(blobs []types.Blob) int {
	var n int
	for _, b := range blobs {
		n += b.Chunks
	}
	return n
}
