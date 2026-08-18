package index

// Between returns the entries whose ordinal falls in [from, to). A zero to is
// treated as unbounded.
func Between(items []Entry, from, to int) []Entry {
	out := make([]Entry, 0)
	for _, e := range items {
		if e.Ord < from {
			continue
		}
		if to > 0 && e.Ord >= to {
			continue
		}
		out = append(out, e)
	}
	return out
}

// GroupStrong buckets entries by their strong address.
func GroupStrong(items []Entry) map[string][]Entry {
	out := map[string][]Entry{}
	for _, e := range items {
		out[e.Strong] = append(out[e.Strong], e)
	}
	return out
}

// UniqueStrongs returns the distinct strong addresses in order of first
// appearance.
func UniqueStrongs(items []Entry) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	for _, e := range items {
		if seen[e.Strong] {
			continue
		}
		seen[e.Strong] = true
		out = append(out, e.Strong)
	}
	return out
}

// HistogramWeak returns a count of entries per weak fingerprint.
func HistogramWeak(items []Entry) map[uint32]int {
	out := map[uint32]int{}
	for _, e := range items {
		out[e.Weak]++
	}
	return out
}
