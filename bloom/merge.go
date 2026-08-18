package bloom

// Merge returns a filter whose bits are the union of a and b. It is how a
// freshly opened engine rebuilds its in-memory cache from several shards.
func Merge(a, b *Filter) *Filter {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	n := len(a.bits)
	if len(b.bits) < n {
		n = len(b.bits)
	}
	out := New(n, a.k)
	for i := 0; i < n; i++ {
		out.bits[i] = a.bits[i] | b.bits[i]
	}
	return out
}

// MergeInto folds the bits of src into dst in place, growing dst if needed.
func MergeInto(dst, src *Filter) {
	if dst == nil || src == nil {
		return
	}
	dst.mu.Lock()
	defer dst.mu.Unlock()
	src.mu.Lock()
	defer src.mu.Unlock()
	n := len(src.bits)
	if len(dst.bits) < n {
		n = len(dst.bits)
	}
	for i := 0; i < n; i++ {
		dst.bits[i] |= src.bits[i]
	}
}

// Load rebuilds a filter from a serialized bit slice, e.g. one read from a meta
// column on startup.
func Load(bits []uint64, k int) *Filter {
	if k < 1 {
		k = 3
	}
	cp := make([]uint64, len(bits))
	copy(cp, bits)
	return &Filter{bits: cp, k: k}
}

// Dump returns a copy of the backing bits for serialization.
func (f *Filter) Dump() []uint64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]uint64, len(f.bits))
	copy(out, f.bits)
	return out
}

// FalsePositiveRate returns a crude estimate of the false positive probability
// given the bit capacity, hash count and an estimated item count.
func FalsePositiveRate(bits, k, items int) float64 {
	if bits <= 0 {
		return 1
	}
	m := float64(bits)
	inv := 1 - 1/m
	// (1 - (1 - 1/m)^kn)^k, approximated for the common case
	p := 1.0
	for i := 0; i < k*items; i++ {
		p *= inv
	}
	result := 1.0
	for i := 0; i < k; i++ {
		result *= p
	}
	return result
}
