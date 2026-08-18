package skiplist

// Keys returns every key in ascending order.
func (l *List) Keys() []string {
	var out []string
	for x := l.head.next[0]; x != nil; x = x.next[0] {
		out = append(out, x.key)
	}
	return out
}

// Range returns the keys whose value lies in [from, to). A zero to is
// unbounded.
func (l *List) Range(from, to string) []string {
	var out []string
	for x := l.head.next[0]; x != nil; x = x.next[0] {
		if x.key < from {
			continue
		}
		if to != "" && x.key >= to {
			break
		}
		out = append(out, x.key)
	}
	return out
}

// First returns the smallest key and its value, or false when empty.
func (l *List) First() (string, int, bool) {
	x := l.head.next[0]
	if x == nil {
		return "", 0, false
	}
	return x.key, x.val, true
}

// Last returns the largest key and its value, or false when empty.
func (l *List) Last() (string, int, bool) {
	x := l.head
	for i := l.max - 1; i >= 0; i-- {
		for x.next[i] != nil {
			x = x.next[i]
		}
	}
	if x == l.head {
		return "", 0, false
	}
	return x.key, x.val, true
}

// ForEach calls fn for every entry in ascending key order.
func (l *List) ForEach(fn func(key string, val int) bool) {
	for x := l.head.next[0]; x != nil; x = x.next[0] {
		if !fn(x.key, x.val) {
			return
		}
	}
}
