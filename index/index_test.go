package index

import "testing"

func TestTableFind(t *testing.T) {
	tbl := New()
	tbl.Add(Entry{Ord: 0, Strong: "aaa", Weak: 1, Size: 10})
	tbl.Add(Entry{Ord: 1, Strong: "bbb", Weak: 2, Size: 20})
	if e, ok := tbl.FindStrong("bbb"); !ok || e.Ord != 1 {
		t.Fatalf("find strong %+v %v", e, ok)
	}
	if e, ok := tbl.FindWeak(1); !ok || e.Strong != "aaa" {
		t.Fatalf("find weak %+v %v", e, ok)
	}
	if _, ok := tbl.FindStrong("zzz"); ok {
		t.Fatal("find missing")
	}
	if tbl.TotalBytes() != 30 {
		t.Fatalf("total %d", tbl.TotalBytes())
	}
}

func TestDedupeAndUnique(t *testing.T) {
	tbl := New()
	tbl.Add(Entry{Strong: "a"})
	tbl.Add(Entry{Strong: "a"})
	tbl.Add(Entry{Strong: "b"})
	d := Dedupe(tbl)
	if d.Len() != 2 {
		t.Fatalf("dedupe %d", d.Len())
	}
	if len(UniqueStrongs(tbl.All())) != 2 {
		t.Fatal("unique")
	}
	if CountStrong(tbl, "a") != 2 {
		t.Fatal("count strong")
	}
}

func TestBetween(t *testing.T) {
	items := []Entry{{Ord: 0}, {Ord: 2}, {Ord: 4}, {Ord: 6}}
	if len(Between(items, 2, 6)) != 2 {
		t.Fatal("between")
	}
	if len(Between(items, 0, 0)) != 4 {
		t.Fatal("between unbounded")
	}
}

func TestHistogram(t *testing.T) {
	items := []Entry{{Weak: 1}, {Weak: 1}, {Weak: 2}}
	h := HistogramWeak(items)
	if h[1] != 2 || h[2] != 1 {
		t.Fatalf("histogram %+v", h)
	}
}

func TestFromStrongs(t *testing.T) {
	tbl := FromStrongs([]string{"x", "y", "z"})
	if tbl.Len() != 3 {
		t.Fatal("from strongs")
	}
}
