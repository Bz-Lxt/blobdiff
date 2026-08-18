package quota

import "sync"

// Counter is a bounded permit counter. The engine uses it to cap how many
// chunks an open instance may hold in memory before an Ingest must flush.
type Counter struct {
	mu    sync.Mutex
	limit int
	used  int
}

// New returns a counter with the given limit, coerced to a positive default.
func New(limit int) *Counter {
	if limit <= 0 {
		limit = 4096
	}
	return &Counter{limit: limit}
}

// Acquire reserves one permit, returning false when the limit is reached.
func (c *Counter) Acquire() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used >= c.limit {
		return false
	}
	c.used++
	return true
}

// Release returns one permit.
func (c *Counter) Release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.used > 0 {
		c.used--
	}
}

// Used returns the current permit count.
func (c *Counter) Used() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.used
}

// Limit returns the configured ceiling.
func (c *Counter) Limit() int { return c.limit }

// SetLimit adjusts the ceiling, which may permit or block further acquires.
func (c *Counter) SetLimit(limit int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if limit > 0 {
		c.limit = limit
	}
}

// Reset returns the counter to zero used.
func (c *Counter) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.used = 0
}
