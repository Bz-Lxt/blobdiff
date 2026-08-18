package skiplist

import "math/rand"

type node struct {
	key  string
	val  int
	next []*node
}

// List is a probabilistically balanced ordered map from string to int. The
// engine uses it to keep an ordered view of chunk addresses so signature and
// delta output stays deterministic across runs.
type List struct {
	head *node
	max  int
}

// New returns an empty list with capacity for eight index levels.
func New() *List {
	return &List{head: &node{next: make([]*node, 8)}, max: 8}
}

func (l *List) level() int {
	n := 1
	for n < l.max && rand.Intn(2) == 0 {
		n++
	}
	return n
}

// Set inserts or updates the value for key.
func (l *List) Set(key string, val int) {
	update := make([]*node, l.max)
	x := l.head
	for i := l.max - 1; i >= 0; i-- {
		for x.next[i] != nil && x.next[i].key < key {
			x = x.next[i]
		}
		update[i] = x
	}
	if x.next[0] != nil && x.next[0].key == key {
		x.next[0].val = val
		return
	}
	lvl := l.level()
	n := &node{key: key, val: val, next: make([]*node, lvl)}
	for i := 0; i < lvl; i++ {
		n.next[i] = update[i].next[i]
		update[i].next[i] = n
	}
}

// Get returns the value for key and whether it was present.
func (l *List) Get(key string) (int, bool) {
	x := l.head
	for i := l.max - 1; i >= 0; i-- {
		for x.next[i] != nil && x.next[i].key < key {
			x = x.next[i]
		}
	}
	x = x.next[0]
	if x != nil && x.key == key {
		return x.val, true
	}
	return 0, false
}

// Delete removes the entry for key, returning whether it existed.
func (l *List) Delete(key string) bool {
	update := make([]*node, l.max)
	x := l.head
	for i := l.max - 1; i >= 0; i-- {
		for x.next[i] != nil && x.next[i].key < key {
			x = x.next[i]
		}
		update[i] = x
	}
	target := x.next[0]
	if target == nil || target.key != key {
		return false
	}
	for i := 0; i < len(target.next); i++ {
		update[i].next[i] = target.next[i]
	}
	return true
}

// Len returns the number of entries.
func (l *List) Len() int {
	n := 0
	for x := l.head.next[0]; x != nil; x = x.next[0] {
		n++
	}
	return n
}
