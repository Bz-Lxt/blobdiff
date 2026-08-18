package chunk

import "github.com/Bz-Lxt/blobdiff/rollsum"

// Boundary scans body with a rolling checksum and returns the first offset at
// which the rolling value marks a content-defined cut point, or -1 if none is
// found before the end. This lets a caller split at natural boundaries instead
// of fixed offsets, which is how rsync-style tools survive insertions in the
// middle of a body.
func Boundary(body []byte, min, max int) int {
	if min <= 0 {
		min = 512
	}
	if max <= 0 || max < min {
		max = 8192
	}
	if len(body) <= min {
		return -1
	}
	r := rollsum.New()
	for i := 0; i < min && i < len(body); i++ {
		r.Update(body[i])
	}
	for i := min; i < len(body); i++ {
		r.Update(body[i])
		if i >= max-1 {
			return max - 1
		}
		if r.IsBoundary() {
			return i + 1
		}
	}
	return -1
}

// SplitVar splits body into variable-length blocks at content-defined
// boundaries, falling back to a fixed size when no boundary is found within the
// max window. It is an alternative to Split for callers that prefer natural
// boundaries; the engine uses Split by default to keep the shared-prefix
// guarantee explicit.
func SplitVar(body []byte, min, max int) [][]byte {
	if len(body) == 0 {
		return nil
	}
	out := make([][]byte, 0, 8)
	off := 0
	for off < len(body) {
		end := Boundary(body[off:], min, max)
		if end <= 0 {
			end = len(body) - off
		}
		part := make([]byte, end)
		copy(part, body[off:off+end])
		out = append(out, part)
		off += end
	}
	return out
}

// AlignWindow adjusts min and max into a valid window pair.
func AlignWindow(min, max int) (int, int) {
	if min <= 0 {
		min = 512
	}
	if max <= 0 || max < min {
		max = min * 16
	}
	return min, max
}
