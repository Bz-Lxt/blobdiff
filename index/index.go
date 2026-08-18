package index

// Entry is one row of a chunk index: where a block lives and how big it is.
type Entry struct {
	Ord    int
	Strong string
	Weak   uint32
	Size   int
}

// Table is an ordered, append-only index of chunk entries. It is the in-memory
// mirror of a signature used to drive a delta pass.
type Table struct{ items []Entry }

// New returns an empty Table.
func New() *Table { return &Table{} }

// Add appends e to the table.
func (t *Table) Add(e Entry) { t.items = append(t.items, e) }

// All returns a copy of the items.
func (t *Table) All() []Entry {
	out := make([]Entry, len(t.items))
	copy(out, t.items)
	return out
}

// Len returns the number of entries.
func (t *Table) Len() int { return len(t.items) }

// At returns the entry at ordinal i.
func (t *Table) At(i int) (Entry, bool) {
	if i < 0 || i >= len(t.items) {
		return Entry{}, false
	}
	return t.items[i], true
}

// FindStrong returns the first entry whose strong address matches, the lookup
// used when a delta literal needs to know whether a chunk already exists.
func (t *Table) FindStrong(strong string) (Entry, bool) {
	for _, e := range t.items {
		if e.Strong == strong {
			return e, true
		}
	}
	return Entry{}, false
}

// FindWeak returns the first entry whose weak fingerprint matches. A positive
// match is a candidate that must be confirmed by a strong comparison.
func (t *Table) FindWeak(weak uint32) (Entry, bool) {
	for _, e := range t.items {
		if e.Weak == weak {
			return e, true
		}
	}
	return Entry{}, false
}

// TotalBytes sums the size of every entry.
func (t *Table) TotalBytes() int64 {
	var n int64
	for _, e := range t.items {
		n += int64(e.Size)
	}
	return n
}
