package bufpool

import "sync"

// Pool reuses byte buffers so the chunking and apply hot paths do not allocate
// a fresh slice per block. It wraps sync.Pool with a fixed target capacity and
// drops buffers that grew beyond eight times the target so a single oversize
// body cannot inflate the retained buffers.
type Pool struct {
	p    sync.Pool
	size int
}

// New returns a Pool with the given target capacity.
func New(size int) *Pool {
	if size < 64 {
		size = 64
	}
	return &Pool{size: size, p: sync.Pool{New: func() any { return make([]byte, 0, size) }}}
}

// Get returns a buffer with zero length and at least the target capacity.
func (p *Pool) Get() []byte {
	b := p.p.Get().([]byte)
	return b[:0]
}

// Put returns b to the pool unless it grew too large.
func (p *Pool) Put(b []byte) {
	if cap(b) > p.size*8 {
		return
	}
	p.p.Put(b[:0])
}

// Size returns the target capacity.
func (p *Pool) Size() int { return p.size }

// GetN returns a buffer of exactly n bytes.
func (p *Pool) GetN(n int) []byte {
	b := p.Get()
	if cap(b) < n {
		b = make([]byte, n)
	}
	return b[:n]
}

// Stats is a snapshot of pool utilization.
type Stats struct {
	Gets uint64
	Puts uint64
}

// Clone returns a fresh copy of b.
func Clone(b []byte) []byte {
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

// AppendCopy appends a copy of src to dst and returns the extended slice.
func AppendCopy(dst, src []byte) []byte {
	return append(dst, src...)
}
