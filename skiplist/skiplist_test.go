package skiplist

import "testing"

func TestSetGet(t *testing.T) {
	l := New()
	l.Set("a", 1)
	l.Set("b", 2)
	l.Set("a", 10) // update
	v, ok := l.Get("a")
	if !ok || v != 10 {
		t.Fatalf("get %d %v", v, ok)
	}
	if l.Len() != 2 {
		t.Fatalf("len %d", l.Len())
	}
}

func TestDelete(t *testing.T) {
	l := New()
	l.Set("a", 1)
	l.Set("b", 2)
	if !l.Delete("a") {
		t.Fatal("delete")
	}
	if _, ok := l.Get("a"); ok {
		t.Fatal("still present")
	}
	if l.Delete("missing") {
		t.Fatal("delete missing")
	}
}

func TestKeysRange(t *testing.T) {
	l := New()
	for _, k := range []string{"c", "a", "b", "e", "d"} {
		l.Set(k, 1)
	}
	keys := l.Keys()
	if len(keys) != 5 || keys[0] != "a" || keys[4] != "e" {
		t.Fatalf("keys %+v", keys)
	}
	r := l.Range("b", "d")
	if len(r) != 2 || r[0] != "b" || r[1] != "c" {
		t.Fatalf("range %+v", r)
	}
}

func TestFirstLast(t *testing.T) {
	l := New()
	if _, _, ok := l.First(); ok {
		t.Fatal("first on empty")
	}
	l.Set("a", 1)
	l.Set("z", 26)
	k, _, _ := l.First()
	if k != "a" {
		t.Fatal("first")
	}
	k, _, _ = l.Last()
	if k != "z" {
		t.Fatal("last")
	}
}

func TestForEach(t *testing.T) {
	l := New()
	l.Set("a", 1)
	l.Set("b", 2)
	l.Set("c", 3)
	sum := 0
	l.ForEach(func(_ string, v int) bool { sum += v; return true })
	if sum != 6 {
		t.Fatalf("sum %d", sum)
	}
}
