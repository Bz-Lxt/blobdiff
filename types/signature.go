package types

import "encoding/json"

// Signature is the exported block table of a blob. Two callers that hold the
// same signature can compute a delta against a new body without re-reading the
// original bytes from disk.
type Signature struct {
	Name   string  `json:"name"`
	Digest string  `json:"digest"`
	Bytes  int64   `json:"bytes"`
	Chunks []Chunk `json:"chunks"`
}

// Len returns the number of chunks in the signature.
func (s Signature) Len() int { return len(s.Chunks) }

// IndexByStrong builds a lookup of chunk ordinal by strong hash. When the same
// content appears more than once in a blob the first occurrence wins, which
// keeps delta output stable across runs.
func (s Signature) IndexByStrong() map[string]int {
	out := make(map[string]int, len(s.Chunks))
	for _, c := range s.Chunks {
		if c.Strong == "" {
			continue
		}
		if _, ok := out[c.Strong]; !ok {
			out[c.Strong] = c.Ord
		}
	}
	return out
}

// TotalWeak folds every weak checksum into a single value so a caller can tell
// at a glance whether two signatures could possibly share content.
func (s Signature) TotalWeak() uint32 {
	var n uint32
	for _, c := range s.Chunks {
		n ^= c.Weak
	}
	return n
}

// BytesOf returns the total byte size covered by the signature.
func (s Signature) BytesOf() int64 {
	if s.Bytes > 0 {
		return s.Bytes
	}
	var n int64
	for _, c := range s.Chunks {
		n += int64(c.Size)
	}
	return n
}

// MarshalSummary returns a compact JSON description without the chunk array,
// used by the list view so large manifests do not flood the page.
func (s Signature) MarshalSummary() ([]byte, error) {
	type summary struct {
		Name   string `json:"name"`
		Digest string `json:"digest"`
		Bytes  int64  `json:"bytes"`
		Chunks int    `json:"chunks"`
	}
	return json.Marshal(summary{Name: s.Name, Digest: s.Digest, Bytes: s.BytesOf(), Chunks: s.Len()})
}
