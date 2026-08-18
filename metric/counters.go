package metric

import "sync"

// Counters is a thread-safe bag of named integer counters surfaced on the ops
// page and the /v1/stats endpoint.
type Counters struct {
	mu sync.Mutex
	m  map[string]int64
}

// New returns an empty counter bag.
func New() *Counters { return &Counters{m: map[string]int64{}} }

// Add increments name by n.
func (c *Counters) Add(name string, n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name] += n
}

// Get returns the current value of name.
func (c *Counters) Get(name string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[name]
}

// Set replaces the value of name.
func (c *Counters) Set(name string, n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name] = n
}

// Snapshot returns a value copy of every counter.
func (c *Counters) Snapshot() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int64, len(c.m))
	for k, v := range c.m {
		out[k] = v
	}
	return out
}

// Reset clears every counter.
func (c *Counters) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m = map[string]int64{}
}

// Names returns the counter names in no particular order.
func (c *Counters) Names() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, 0, len(c.m))
	for k := range c.m {
		out = append(out, k)
	}
	return out
}
