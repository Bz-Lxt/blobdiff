package codec

import "testing"

func TestFrameRoundTrip(t *testing.T) {
	msgs := [][]byte{[]byte("hello"), []byte("world"), []byte("foo"), nil}
	var buf []byte
	for _, m := range msgs {
		buf = AppendFrame(buf, m)
	}
	out, n := Unframe(buf)
	if n != len(buf) {
		t.Fatalf("consumed %d of %d", n, len(buf))
	}
	if len(out) != len(msgs) {
		t.Fatalf("want %d frames got %d", len(msgs), len(out))
	}
	for i, m := range msgs {
		if string(out[i]) != string(m) {
			t.Fatalf("frame %d: %q != %q", i, out[i], m)
		}
	}
}

func TestVarintRoundTrip(t *testing.T) {
	nums := []uint64{0, 1, 127, 128, 16383, 1 << 20, 1 << 40, 0xFFFFFFFFFFFFFFFF}
	for _, n := range nums {
		b := PutUvarint(n)
		got, sz := Uvarint(b)
		if got != n || sz != len(b) {
			t.Fatalf("varint %d: got %d sz %d", n, got, sz)
		}
	}
}

func TestEncodeSizes(t *testing.T) {
	sizes := []int{1, 2048, 100, 0, 4096}
	b := EncodeSizes(sizes)
	got := DecodeSizes(b)
	if len(got) != len(sizes) {
		t.Fatalf("len %d", len(got))
	}
	for i, s := range sizes {
		if got[i] != s {
			t.Fatalf("size %d: %d != %d", i, got[i], s)
		}
	}
}

func TestDeltaCodec(t *testing.T) {
	nums := []uint64{10, 15, 16, 20, 1000}
	enc := DeltaEncode(nums)
	dec := DeltaDecode(enc)
	for i, n := range nums {
		if dec[i] != n {
			t.Fatalf("delta %d: %d != %d", i, dec[i], n)
		}
	}
}

func TestZigzag(t *testing.T) {
	for _, n := range []int64{-1000, -1, 0, 1, 1000} {
		if ZigzagDecode(ZigzagEncode(n)) != n {
			t.Fatalf("zigzag %d", n)
		}
	}
}

func TestOffsets(t *testing.T) {
	offs := []int64{0, 100, 50, -20, 2048}
	b := EncodeOffsets(offs)
	got := DecodeOffsets(b)
	if len(got) != len(offs) {
		t.Fatalf("len %d", len(got))
	}
	for i, o := range offs {
		if got[i] != o {
			t.Fatalf("off %d: %d != %d", i, got[i], o)
		}
	}
}

func TestCountFrames(t *testing.T) {
	var buf []byte
	buf = AppendFrame(buf, []byte("a"))
	buf = AppendFrame(buf, []byte("bb"))
	if CountFrames(buf) != 2 {
		t.Fatalf("count %d", CountFrames(buf))
	}
}
