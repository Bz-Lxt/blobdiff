package types

import "testing"

func TestBlobShortDigest(t *testing.T) {
	b := Blob{Digest: "abcdef1234", Chunks: 1, Bytes: 10}
	if b.ShortDigest(4) != "abcd" {
		t.Fatal("short digest")
	}
	if b.ShortDigest(0) != "abcdef1234" {
		t.Fatal("short digest 0")
	}
	if !b.IsEmpty() && b.Chunks != 0 {
		// b is not empty
	} else {
		t.Fatal("isempty")
	}
	empty := Blob{}
	if !empty.IsEmpty() {
		t.Fatal("empty should be empty")
	}
}

func TestSignatureIndexByStrong(t *testing.T) {
	s := Signature{Chunks: []Chunk{{Ord: 0, Strong: "a", Weak: 1}, {Ord: 1, Strong: "b", Weak: 2}, {Ord: 2, Strong: "a", Weak: 4}}}
	idx := s.IndexByStrong()
	if idx["a"] != 0 {
		t.Fatal("first occurrence wins")
	}
	if s.Len() != 3 {
		t.Fatal("len")
	}
	if s.TotalWeak() == 0 {
		t.Fatal("total weak")
	}
	if s.TotalWeak() != 1^2^4 {
		t.Fatalf("total weak %d", s.TotalWeak())
	}
}

func TestDeltaRatio(t *testing.T) {
	d := Delta{Ops: []DeltaOp{{Kind: OpCopy}, {Kind: OpCopy}, {Kind: OpLiteral, Data: []byte("x")}}}
	if d.Copies() != 2 || d.Literals() != 1 {
		t.Fatalf("counts copies=%d lit=%d", d.Copies(), d.Literals())
	}
	if d.LiteralBytes() != 1 {
		t.Fatal("literal bytes")
	}
	if d.Ratio() <= 0 {
		t.Fatal("ratio")
	}
}

func TestClassify(t *testing.T) {
	if Classify(ErrNotFound) != "not_found" {
		t.Fatal("classify")
	}
	if Classify(nil) != "ok" {
		t.Fatal("classify nil")
	}
	if !IsRetryable(ErrQuota) {
		t.Fatal("retryable")
	}
	if IsRetryable(ErrInvalid) {
		t.Fatal("not retryable")
	}
}

func TestStatusTerminal(t *testing.T) {
	if !IsTerminal(StatusIngested) {
		t.Fatal("terminal")
	}
	if IsTerminal(StatusStale) {
		t.Fatal("stale not terminal")
	}
}

func TestChunkEqual(t *testing.T) {
	a := Chunk{Strong: "x"}
	b := Chunk{Strong: "x"}
	if !a.EqualStrong(b) {
		t.Fatal("equal")
	}
	if !a.IsLiteral() && a.Strong != "" {
		// a is not literal
	} else {
		t.Fatal("literal check")
	}
	c := Chunk{}
	if !c.IsLiteral() {
		t.Fatal("empty chunk is literal")
	}
}

func TestStatsApply(t *testing.T) {
	s := Stats{}
	s.Apply(map[string]int{"a": 1, "b": 2})
	if s.Counters["a"] != 1 || s.Counters["b"] != 2 {
		t.Fatal("apply")
	}
	if s.Summary() != "empty" {
		t.Fatal("empty summary")
	}
	s.Blobs = 5
	if s.Summary() != "active" {
		t.Fatal("active summary")
	}
}

func TestDeltaWalk(t *testing.T) {
	d := Delta{Ops: []DeltaOp{{Kind: OpCopy, Strong: "a"}, {Kind: OpLiteral}}}
	n := 0
	_ = d.Walk(func(DeltaOp) error { n++; return nil })
	if n != 2 {
		t.Fatalf("walk %d", n)
	}
}
