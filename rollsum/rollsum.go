package rollsum

// Adler is a classic Adler-32 style rolling checksum. It is cheap to advance by
// one byte and is the weak signature engine used to spot candidate block
// matches during a delta pass.
//
// The checksum maintains two running sums: a is the sum of bytes, b is the sum
// of the a values. Both are kept modulo 65521.
type Adler struct {
	a, b uint32
	n    int
}

// New returns an Adler checksum seeded with the standard initial state.
func New() *Adler { return &Adler{a: 1, b: 0} }

// Init seeds the checksum from an existing window of bytes, used when a delta
// pass needs to land on an arbitrary offset rather than the start of the body.
func (r *Adler) Init(window []byte) {
	r.a = 1
	r.b = 0
	for _, c := range window {
		r.a += uint32(c)
		r.b += r.a
	}
	r.a %= 65521
	r.b %= 65521
	r.n = len(window)
}

// Roll advances the checksum by dropping out and accepting a single byte. The
// caller is responsible for keeping window length consistent; the rolling form
// assumes a fixed-length window sliding across the body.
func (r *Adler) Roll(out, in byte, window int) {
	if window <= 0 {
		window = r.n
	}
	r.a = (r.a + uint32(in) - uint32(out) + 65521) % 65521
	r.b = (r.b + r.a - uint32(out)*uint32(window) - 1 + 65521*uint32(window)) % 65521
}

// Update appends a byte without removing one, growing the effective window.
func (r *Adler) Update(in byte) {
	r.a = (r.a + uint32(in)) % 65521
	r.b = (r.b + r.a) % 65521
	r.n++
}

// Value returns the current 32-bit checksum.
func (r *Adler) Value() uint32 { return (r.b << 16) | r.a }

// Len returns the number of bytes currently folded into the checksum.
func (r *Adler) Len() int { return r.n }

// Reset returns the checksum to its initial state.
func (r *Adler) Reset() { r.a = 1; r.b = 0; r.n = 0 }

// Sum returns the Adler-32 of body in one pass, the non-rolling convenience
// form used to tag full chunks.
func Sum(body []byte) uint32 {
	r := New()
	for _, c := range body {
		r.Update(c)
	}
	return r.Value()
}

// SplitMask is the boundary mask for content-defined chunking. A rolling
// checksum whose low bits match SplitMask marks a cut point.
const SplitMask uint32 = (1 << 11) - 1

// IsBoundary reports whether the current rolling value marks a cut point.
func (r *Adler) IsBoundary() bool { return r.Value()&SplitMask == SplitMask }
