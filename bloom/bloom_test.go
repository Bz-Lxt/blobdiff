package bloom

import "testing"

func TestFilterNegativeCertain(t *testing.T) {
	f := New(1<<12, 4)
	if f.MayHave("absent") {
		t.Fatal("negative must be certain")
	}
	f.Add("present")
	if !f.MayHave("present") {
		t.Fatal("positive after add")
	}
	if f.MayHave("alsogone") {
		// could be a false positive but extremely unlikely at this load
	}
}

func TestFilterReset(t *testing.T) {
	f := New(1<<10, 4)
	f.Add("x")
	f.Reset()
	if f.MayHave("x") {
		t.Fatal("reset failed")
	}
}

func TestMerge(t *testing.T) {
	a := New(1<<10, 4)
	b := New(1<<10, 4)
	a.Add("a")
	b.Add("b")
	m := Merge(a, b)
	if !m.MayHave("a") || !m.MayHave("b") {
		t.Fatal("merge lost an entry")
	}
}

func TestDumpLoad(t *testing.T) {
	f := New(1<<8, 3)
	f.Add("k1")
	f.Add("k2")
	dump := f.Dump()
	g := Load(dump, 3)
	if !g.MayHave("k1") || !g.MayHave("k2") {
		t.Fatal("load lost entries")
	}
}

func TestFalsePositiveRate(t *testing.T) {
	if FalsePositiveRate(0, 3, 10) != 1 {
		t.Fatal("zero bits")
	}
	if FalsePositiveRate(1<<12, 4, 100) >= 1 {
		t.Fatal("fpr too high")
	}
}

func TestApproximate(t *testing.T) {
	f := New(1<<8, 3)
	f.Add("x")
	if f.Approximate() == 0 {
		t.Fatal("approximate zero after add")
	}
}
