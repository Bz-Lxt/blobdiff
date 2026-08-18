package chunk

import "github.com/Bz-Lxt/blobdiff/config"

// Split divides body into fixed-size blocks of at most size bytes. The final
// block may be shorter. A non-positive size falls back to the configured
// default so a caller that passes zero still gets sensible boundaries.
//
// Fixed-size chunking from offset zero is what guarantees that two bodies
// differing only in their tail share every common block: the shared prefix is
// cut at the same offsets and therefore hashes to the same content address.
func Split(body []byte, size int) [][]byte {
	if size <= 0 {
		size = 2048
	}
	size, _ = config.ChunkBounds(size)
	if len(body) == 0 {
		return nil
	}
	out := make([][]byte, 0, (len(body)+size-1)/size)
	for i := 0; i < len(body); i += size {
		j := i + size
		if j > len(body) {
			j = len(body)
		}
		part := make([]byte, j-i)
		copy(part, body[i:j])
		out = append(out, part)
	}
	return out
}

// Concat joins blocks back into a single buffer.
func Concat(parts [][]byte) []byte {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	out := make([]byte, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// Count returns how many blocks Split would produce for a body of n bytes.
func Count(n, size int) int {
	if n <= 0 {
		return 0
	}
	if size <= 0 {
		size = 2048
	}
	return (n + size - 1) / size
}

// OffsetOf returns the byte offset of block ordinal ord given a block size.
func OffsetOf(ord, size int) int {
	if size <= 0 {
		size = 2048
	}
	return ord * size
}

// OrdAt returns the block ordinal that contains byte offset off.
func OrdAt(off, size int) int {
	if size <= 0 {
		size = 2048
	}
	return off / size
}
