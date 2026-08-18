package digest

// Hash is a 16-byte content address. It is the typed counterpart of a hex
// digest string, used internally when many addresses are kept in memory so the
// comparison cost does not depend on string length.
type Hash [16]byte

// FromBytes copies up to 16 bytes from b into a Hash, zero-padding the rest.
func FromBytes(b []byte) Hash {
	var h Hash
	n := len(b)
	if n > 16 {
		n = 16
	}
	copy(h[:], b[:n])
	return h
}

// Equal reports whether two hashes match.
func (h Hash) Equal(o Hash) bool { return h == o }

// Hex returns the canonical lowercase hex form.
func (h Hash) Hex() string { return Encode(h[:]) }

// Compare returns -1, 0 or +1 following lexicographic order.
func (h Hash) Compare(o Hash) int {
	for i := 0; i < 16; i++ {
		if h[i] < o[i] {
			return -1
		}
		if h[i] > o[i] {
			return 1
		}
	}
	return 0
}
