package index

// FromOffsets builds a table from a flat offset list, all assigned to one name.
func FromOffsets(offs []uint64, name string) *Table {
	t := New()
	for _, o := range offs {
		t.Add(Entry{Ord: int(o), Strong: name})
	}
	return t
}

// FromStrongs builds a table from a list of strong addresses.
func FromStrongs(strongs []string) *Table {
	t := New()
	for i, s := range strongs {
		t.Add(Entry{Ord: i, Strong: s})
	}
	return t
}

// Dedupe returns a table that keeps only the first occurrence of each strong
// address, the shape a signature takes when used as a lookup.
func Dedupe(t *Table) *Table {
	seen := map[string]bool{}
	out := New()
	for _, e := range t.items {
		if seen[e.Strong] {
			continue
		}
		seen[e.Strong] = true
		out.Add(e)
	}
	return out
}

// CountStrong returns how many entries share strong.
func CountStrong(t *Table, strong string) int {
	n := 0
	for _, e := range t.items {
		if e.Strong == strong {
			n++
		}
	}
	return n
}

// Filter returns a table containing only entries for which keep returns true.
func Filter(t *Table, keep func(Entry) bool) *Table {
	out := New()
	for _, e := range t.items {
		if keep(e) {
			out.Add(e)
		}
	}
	return out
}
