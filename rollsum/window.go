package rollsum

// Window holds the byte ring buffer that backs a rolling Adler checksum. The
// checksum needs to remember the window contents so it knows which byte is
// leaving on each Roll call.
type Window struct {
	buf  []byte
	head int
	full bool
}

// NewWindow returns a Window of capacity n.
func NewWindow(n int) *Window {
	if n < 1 {
		n = 1
	}
	return &Window{buf: make([]byte, n)}
}

// Push appends a byte and returns the byte it evicted, if any. The boolean is
// false until the window has been filled once.
func (w *Window) Push(b byte) (byte, bool) {
	out := w.buf[w.head]
	had := w.full
	w.buf[w.head] = b
	w.head = (w.head + 1) % len(w.buf)
	if w.head == 0 {
		w.full = true
	}
	return out, had
}

// Len returns the number of bytes currently in the window.
func (w *Window) Len() int {
	if w.full {
		return len(w.buf)
	}
	return w.head
}

// Cap returns the window capacity.
func (w *Window) Cap() int { return len(w.buf) }

// Reset empties the window.
func (w *Window) Reset() { w.head = 0; w.full = false }

// Bytes returns a copy of the window contents in insertion order.
func (w *Window) Bytes() []byte {
	n := w.Len()
	out := make([]byte, n)
	start := w.head
	if !w.full {
		start = 0
	}
	for i := 0; i < n; i++ {
		out[i] = w.buf[(start+i)%len(w.buf)]
	}
	return out
}

// At returns the byte at logical position i.
func (w *Window) At(i int) (byte, bool) {
	if i < 0 || i >= w.Len() {
		return 0, false
	}
	start := w.head
	if !w.full {
		start = 0
	}
	return w.buf[(start+i)%len(w.buf)], true
}
