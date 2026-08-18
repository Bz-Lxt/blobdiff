package digest

import (
	"crypto/sha256"
	"encoding/binary"
)

// Sum returns the hex SHA-256 of body, the content address used as the chunk
// file name and the deduplication key.
func Sum(body []byte) string {
	sum := sha256.Sum256(body)
	return Encode(sum[:])
}

// SumString is the string convenience form of Sum.
func SumString(s string) string { return Sum([]byte(s)) }

// Reader computes a strong digest incrementally over a sequence of writes. It
// is used by the engine to fingerprint a body that is being reassembled from
// chunks without holding the whole reconstruction in memory.
type Reader struct {
	h interface {
		Write([]byte) (int, error)
		Sum([]byte) []byte
		Reset()
	}
	n int64
}

// NewReader returns a Reader backed by SHA-256.
func NewReader() *Reader {
	return &Reader{h: sha256.New()}
}

// Write feeds bytes into the rolling digest.
func (r *Reader) Write(p []byte) (int, error) {
	n, err := r.h.Write(p)
	r.n += int64(n)
	return n, err
}

// Sum returns the current hex digest without resetting state.
func (r *Reader) Sum() string {
	return Encode(r.h.Sum(nil))
}

// Reset returns the reader to its initial state.
func (r *Reader) Reset() {
	r.h.Reset()
	r.n = 0
}

// N returns the total bytes written.
func (r *Reader) N() int64 { return r.n }

// Mix64 folds an arbitrary number of byte parts into a 64-bit value. It is used
// to derive compact identifiers such as bloom seeds and weak-checksum seeds
// from a stable source without exposing the full digest.
func Mix64(parts ...[]byte) uint64 {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write(p)
	}
	sum := h.Sum(nil)
	return binary.BigEndian.Uint64(sum[:8])
}

// CRC32 is a table-free cyclic redundancy check used as a secondary integrity
// tag on chunk files. It is intentionally not the weak rolling checksum; the
// weak checksum lives in the rollsum package because it needs a rolling form.
func CRC32(body []byte) uint32 {
	var n uint32 = 0xFFFFFFFF
	for _, b := range body {
		n ^= uint32(b)
		for i := 0; i < 8; i++ {
			if n&1 == 1 {
				n = (n >> 1) ^ 0xEDB88320
			} else {
				n >>= 1
			}
		}
	}
	return n ^ 0xFFFFFFFF
}
