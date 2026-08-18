package bitset

// Union returns a new set whose bits are the union of a and b.
func Union(a, b *Set) *Set {
	n := len(a.w)
	if len(b.w) > n {
		n = len(b.w)
	}
	out := &Set{w: make([]uint64, n)}
	for i := 0; i < n; i++ {
		var x, y uint64
		if i < len(a.w) {
			x = a.w[i]
		}
		if i < len(b.w) {
			y = b.w[i]
		}
		out.w[i] = x | y
	}
	return out
}

// Intersect returns a new set whose bits are the intersection of a and b.
func Intersect(a, b *Set) *Set {
	n := len(a.w)
	if len(b.w) < n {
		n = len(b.w)
	}
	out := &Set{w: make([]uint64, n)}
	for i := 0; i < n; i++ {
		out.w[i] = a.w[i] & b.w[i]
	}
	return out
}

// Subtract returns a new set with every bit in a that is not in b.
func Subtract(a, b *Set) *Set {
	out := &Set{w: make([]uint64, len(a.w))}
	for i := 0; i < len(a.w); i++ {
		var y uint64
		if i < len(b.w) {
			y = b.w[i]
		}
		out.w[i] = a.w[i] &^ y
	}
	return out
}

// Equal reports whether a and b hold the same bits.
func Equal(a, b *Set) bool {
	n := len(a.w)
	if len(b.w) != n {
		return false
	}
	for i := 0; i < n; i++ {
		if a.w[i] != b.w[i] {
			return false
		}
	}
	return true
}

// Card returns the number of set bits, the package-level spelling of Set.Count.
func Card(s *Set) int { return s.Count() }
