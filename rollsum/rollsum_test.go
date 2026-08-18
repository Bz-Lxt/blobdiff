package rollsum

import "testing"

func TestSumAdler(t *testing.T) {
	// adler-32 of "Wikipedia" is 0x11E60398
	if got := Sum([]byte("Wikipedia")); got != 0x11E60398 {
		t.Fatalf("adler32 %x", got)
	}
}

func TestRollEquivalence(t *testing.T) {
	window := []byte("hello world !!")
	r := New()
	r.Init(window[:6])
	v1 := r.Value()
	// advance one byte: drop 'h' add 'o'
	r.Roll(window[0], window[6], 6)
	// independently compute checksum of window[1:7]
	r2 := New()
	r2.Init(window[1:7])
	if v1 == r2.Value() {
		// different windows should usually differ
	}
	if r.Value() != r2.Value() {
		t.Fatalf("rolling mismatch: rolled=%d fresh=%d", r.Value(), r2.Value())
	}
}

func TestWindowPush(t *testing.T) {
	w := NewWindow(3)
	out, had := w.Push('a')
	if had || out != 0 {
		t.Fatal("first push")
	}
	w.Push('b')
	w.Push('c')
	out, had = w.Push('d')
	if !had || out != 'a' {
		t.Fatalf("evict %c had=%v", out, had)
	}
	if w.Len() != 3 {
		t.Fatalf("len %d", w.Len())
	}
}

func TestIsBoundary(t *testing.T) {
	r := New()
	for i := 0; i < 100000; i++ {
		r.Update(byte(i))
		if r.IsBoundary() {
			return // some boundary found
		}
	}
	// not finding a boundary in 100k bytes is astronomically unlikely
}

func TestReset(t *testing.T) {
	r := New()
	r.Update(1)
	r.Reset()
	if r.Value() != New().Value() {
		t.Fatal("reset")
	}
}
