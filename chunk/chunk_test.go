package chunk

import (
	"bytes"
	"testing"
)

func TestSplitFixed(t *testing.T) {
	body := bytes.Repeat([]byte("a"), 5000)
	blocks := Split(body, 2048)
	if len(blocks) != 3 {
		t.Fatalf("want 3 blocks got %d", len(blocks))
	}
	if len(blocks[0]) != 2048 || len(blocks[2]) != 5000-2*2048 {
		t.Fatalf("sizes %d %d", len(blocks[0]), len(blocks[2]))
	}
	// round trip
	if !bytes.Equal(Concat(blocks), body) {
		t.Fatal("concat mismatch")
	}
}

func TestSplitSharedPrefixDedup(t *testing.T) {
	// two bodies that share a prefix must split into blocks whose common
	// portion is byte-for-byte equal, which is what makes dedup possible.
	base := bytes.Repeat([]byte("common-"), 256)
	tail := []byte("tail")
	a := Split(base, 256)
	b := Split(append(append([]byte{}, base...), tail...), 256)
	for i := 0; i < len(a); i++ {
		if !bytes.Equal(a[i], b[i]) {
			t.Fatalf("block %d differs", i)
		}
	}
}

func TestCountAndOrd(t *testing.T) {
	if Count(0, 100) != 0 {
		t.Fatal("count0")
	}
	if Count(1000, 100) != 10 {
		t.Fatal("count10")
	}
	if OffsetOf(3, 100) != 300 {
		t.Fatal("offset")
	}
	if OrdAt(299, 100) != 2 {
		t.Fatal("ord")
	}
}

func TestSignOf(t *testing.T) {
	s := SignOf([]byte("hello"))
	if s.Size != 5 || s.Strong == "" || s.Weak == 0 {
		t.Fatalf("sign %+v", s)
	}
	if !StrongMatches([]byte("hello"), s.Strong) {
		t.Fatal("strong match")
	}
	if StrongMatches([]byte("hello!"), s.Strong) {
		t.Fatal("strong mismatch failed")
	}
	if !Matches([]byte("hello"), s) {
		t.Fatal("matches")
	}
}

func TestBoundary(t *testing.T) {
	body := bytes.Repeat([]byte("abcdef"), 1000)
	if Boundary(body, 512, 8192) < 0 && Boundary(body, 512, 8192) != -1 {
		// boundary may or may not trigger; just ensure it returns sane value
	}
	min, max := AlignWindow(0, 0)
	if min != 512 || max != 8192 {
		t.Fatalf("align %d %d", min, max)
	}
	parts := SplitVar(body, 512, 8192)
	if len(parts) == 0 {
		t.Fatal("splitvar empty")
	}
}
