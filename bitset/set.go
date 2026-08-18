package bitset

// Set is a growable bit set used to track which chunk ordinals in a manifest
// have been covered during a delta or verify pass.
type Set struct{ w []uint64 }

// New returns a set preallocated for n bits.
func New(n int) *Set {
	if n < 64 {
		n = 64
	}
	return &Set{w: make([]uint64, (n+63)/64)}
}

// Add sets bit i, growing the set if needed.
func (s *Set) Add(i int) {
	if i < 0 {
		return
	}
	for i/64 >= len(s.w) {
		s.w = append(s.w, 0)
	}
	s.w[i/64] |= 1 << uint(i%64)
}

// Has reports whether bit i is set.
func (s *Set) Has(i int) bool {
	if i < 0 || i/64 >= len(s.w) {
		return false
	}
	return s.w[i/64]&(1<<uint(i%64)) != 0
}

// Remove clears bit i.
func (s *Set) Remove(i int) {
	if i < 0 || i/64 >= len(s.w) {
		return
	}
	s.w[i/64] &^= 1 << uint(i%64)
}

// Count returns the number of set bits.
func (s *Set) Count() int {
	n := 0
	for _, w := range s.w {
		x := w
		for x != 0 {
			x &= x - 1
			n++
		}
	}
	return n
}

// Len returns the highest bit index that could be set plus one.
func (s *Set) Len() int { return len(s.w) * 64 }

// All returns every set bit index in ascending order.
func (s *Set) All() []int {
	out := make([]int, 0, s.Count())
	for i, w := range s.w {
		for b := 0; b < 64; b++ {
			if w&(1<<uint(b)) != 0 {
				out = append(out, i*64+b)
			}
		}
	}
	return out
}

// Reset clears every bit without releasing the backing array.
func (s *Set) Reset() {
	for i := range s.w {
		s.w[i] = 0
	}
}

// Full reports whether every bit from 0 to n-1 is set.
func (s *Set) Full(n int) bool {
	for i := 0; i < n; i++ {
		if !s.Has(i) {
			return false
		}
	}
	return true
}
