package bloom

import "sync"

// Filter is a counting-free bloom filter used as a fast chunk-existence cache in
// front of SQLite. It is probabilistic: a negative answer is authoritative and
// a positive answer still requires a catalog lookup to confirm.
type Filter struct {
	mu   sync.Mutex
	bits []uint64
	k    int
}

// New returns a filter with n bits worth of capacity and k hash functions. The
// defaults guard against nonsensical zero inputs.
func New(n, k int) *Filter {
	if n < 8 {
		n = 8
	}
	if k < 1 {
		k = 3
	}
	return &Filter{bits: make([]uint64, n), k: k}
}

// hash derives the i-th independent hash of s using an FNV-style fold.
func hash(s string, seed int) uint64 {
	var h uint64 = 14695981039346656037 ^ uint64(seed)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}

// Add records the presence of s. Concurrent Add and MayHave are safe.
func (f *Filter) Add(s string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := 0; i < f.k; i++ {
		h := hash(s, i)
		idx := int(h % uint64(len(f.bits)*64))
		f.bits[idx/64] |= 1 << uint(idx%64)
	}
}

// MayHave reports whether s might be present. A false return is certain.
func (f *Filter) MayHave(s string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := 0; i < f.k; i++ {
		h := hash(s, i)
		idx := int(h % uint64(len(f.bits)*64))
		if f.bits[idx/64]&(1<<uint(idx%64)) == 0 {
			return false
		}
	}
	return true
}

// Size returns the bit capacity.
func (f *Filter) Size() int { return len(f.bits) * 64 }

// Reset clears every bit.
func (f *Filter) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.bits {
		f.bits[i] = 0
	}
}

// Approximate returns a rough lower bound on the number of set bits.
func (f *Filter) Approximate() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, w := range f.bits {
		x := w
		for x != 0 {
			x &= x - 1
			n++
		}
	}
	return n
}
