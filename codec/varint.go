package codec

// PutUvarint encodes n as a variable-length unsigned integer.
func PutUvarint(n uint64) []byte {
	var out []byte
	for n >= 0x80 {
		out = append(out, byte(n)|0x80)
		n >>= 7
	}
	out = append(out, byte(n))
	return out
}

// Uvarint decodes a varint from b, returning the value and the number of bytes
// consumed. A return of zero length means the buffer held no complete value.
func Uvarint(b []byte) (uint64, int) {
	var n uint64
	var s uint
	for i, c := range b {
		if c < 0x80 {
			return n | uint64(c)<<s, i + 1
		}
		n |= uint64(c&0x7f) << s
		s += 7
		if s > 63 {
			return 0, -1
		}
	}
	return 0, 0
}

// PutUvarintN encodes a slice of integers as concatenated varints.
func PutUvarintN(nums []uint64) []byte {
	var out []byte
	for _, n := range nums {
		out = append(out, PutUvarint(n)...)
	}
	return out
}

// UvarintN decodes exactly n varints from b, or returns nil on a short input.
func UvarintN(b []byte, n int) []uint64 {
	out := make([]uint64, 0, n)
	for i := 0; i < n; i++ {
		v, sz := Uvarint(b)
		if sz <= 0 {
			return nil
		}
		out = append(out, v)
		b = b[sz:]
	}
	return out
}

// SizeUvarint reports how many bytes PutUvarint would emit for n.
func SizeUvarint(n uint64) int {
	size := 1
	for n >= 0x80 {
		n >>= 7
		size++
	}
	return size
}

// EncodeSizes is a convenience that encodes a []int as varints, used by the
// engine to store the per-chunk size list compactly in a single column.
func EncodeSizes(sizes []int) []byte {
	out := make([]byte, 0, len(sizes))
	for _, s := range sizes {
		out = append(out, PutUvarint(uint64(s))...)
	}
	return out
}

// DecodeSizes inverts EncodeSizes.
func DecodeSizes(b []byte) []int {
	var out []int
	for len(b) > 0 {
		v, sz := Uvarint(b)
		if sz <= 0 {
			return out
		}
		out = append(out, int(v))
		b = b[sz:]
	}
	return out
}
