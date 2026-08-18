package bitset

import "testing"

func TestSetAddHas(t *testing.T) {
	s := New(128)
	s.Add(5)
	s.Add(100)
	if !s.Has(5) || !s.Has(100) {
		t.Fatal("has failed")
	}
	if s.Has(6) {
		t.Fatal("false positive")
	}
	if s.Count() != 2 {
		t.Fatalf("count %d", s.Count())
	}
}

func TestSetRemove(t *testing.T) {
	s := New(64)
	s.Add(3)
	s.Remove(3)
	if s.Has(3) {
		t.Fatal("remove failed")
	}
}

func TestSetAll(t *testing.T) {
	s := New(64)
	s.Add(1)
	s.Add(3)
	s.Add(5)
	all := s.All()
	if len(all) != 3 || all[0] != 1 || all[2] != 5 {
		t.Fatalf("all %+v", all)
	}
}

func TestSetFull(t *testing.T) {
	s := New(64)
	for i := 0; i < 4; i++ {
		s.Add(i)
	}
	if !s.Full(4) {
		t.Fatal("full failed")
	}
	if s.Full(5) {
		t.Fatal("full false positive")
	}
}

func TestUnionIntersect(t *testing.T) {
	a := New(64)
	a.Add(1)
	a.Add(2)
	b := New(64)
	b.Add(2)
	b.Add(3)
	u := Union(a, b)
	if u.Count() != 3 {
		t.Fatalf("union %d", u.Count())
	}
	i := Intersect(a, b)
	if i.Count() != 1 || !i.Has(2) {
		t.Fatalf("intersect %d", i.Count())
	}
	d := Subtract(a, b)
	if !d.Has(1) || d.Has(2) {
		t.Fatal("subtract")
	}
}

func TestEqual(t *testing.T) {
	a := New(64)
	b := New(64)
	a.Add(1)
	if Equal(a, b) {
		t.Fatal("equal false positive")
	}
	b.Add(1)
	if !Equal(a, b) {
		t.Fatal("equal false negative")
	}
}
