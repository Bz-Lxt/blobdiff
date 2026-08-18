package event

import "sync"

// Event is one entry in the recent-activity ring. Kind is the operation name,
// ID is the affected blob, Note is a free-form detail and Err carries an error
// category when the event records a failure.
type Event struct {
	Kind  string
	ID    string
	Note  string
	Err   string
	Stamp string
}

// Bus is a bounded ring buffer of recent events, the backing store for the
// "recent errors" view on the ops page. It is safe for concurrent use.
type Bus struct {
	mu   sync.Mutex
	cap  int
	buf  []Event
	head int
}

// New returns a bus holding up to cap recent events.
func New(cap int) *Bus {
	if cap < 4 {
		cap = 64
	}
	return &Bus{cap: cap, buf: make([]Event, 0, cap)}
}

// Publish appends ev, evicting the oldest entry once the ring is full.
func (b *Bus) Publish(ev Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.buf) < b.cap {
		b.buf = append(b.buf, ev)
		return
	}
	b.buf[b.head] = ev
	b.head = (b.head + 1) % b.cap
}

// List returns the events in chronological order, oldest first.
func (b *Bus) List() []Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.buf) < b.cap {
		out := make([]Event, len(b.buf))
		copy(out, b.buf)
		return out
	}
	out := make([]Event, 0, b.cap)
	out = append(out, b.buf[b.head:]...)
	out = append(out, b.buf[:b.head]...)
	return out
}

// Reset empties the ring.
func (b *Bus) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = b.buf[:0]
	b.head = 0
}

// Cap returns the ring capacity.
func (b *Bus) Cap() int { return b.cap }

// Len returns the number of stored events.
func (b *Bus) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.buf)
}
