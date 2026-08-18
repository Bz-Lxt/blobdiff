package quota

import "sync"

// Bucket is a weighted permit bucket: the engine uses it to track how many
// bytes a series of ingests has absorbed against a soft ceiling. Unlike the
// plain Counter, a Bucket releases a variable amount so a large blob returns
// more headroom than a small one.
type Bucket struct {
	mu      sync.Mutex
	limit   int64
	used    int64
	high    int64
	refused int64
}

// NewBucket returns a bucket with the given byte ceiling. A non-positive limit
// is coerced to a generous default so a misconfigured service still admits work.
func NewBucket(limit int64) *Bucket {
	if limit <= 0 {
		limit = 1 << 30
	}
	return &Bucket{limit: limit}
}

// Take reserves n bytes. It returns false when the reservation would cross the
// ceiling, leaving the bucket untouched so a failed acquire does not leak.
func (b *Bucket) Take(n int64) bool {
	if n <= 0 {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.used+n > b.limit {
		b.refused++
		return false
	}
	b.used += n
	if b.used > b.high {
		b.high = b.used
	}
	return true
}

// Release returns n bytes to the pool. It never drops below zero.
func (b *Bucket) Release(n int64) {
	if n <= 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.used -= n
	if b.used < 0 {
		b.used = 0
	}
}

// Used returns the current byte usage.
func (b *Bucket) Used() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.used
}

// Limit returns the configured ceiling.
func (b *Bucket) Limit() int64 { return b.limit }

// Remaining returns how many bytes are still free.
func (b *Bucket) Remaining() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.limit - b.used
}

// HighWater returns the peak usage observed since the bucket was created or
// last reset. It is the number the ops page shows to size the next limit bump.
func (b *Bucket) HighWater() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.high
}

// Refused returns how many Take calls were rejected, a leading indicator that
// the limit is too tight.
func (b *Bucket) Refused() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.refused
}

// UsageRatio returns used/limit, guarding against a zero limit.
func (b *Bucket) UsageRatio() float64 {
	if b.limit <= 0 {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return float64(b.used) / float64(b.limit)
}

// SetLimit adjusts the ceiling. A lower limit than current usage does not evict
// existing bytes; it simply blocks further acquires until usage drains.
func (b *Bucket) SetLimit(limit int64) {
	if limit <= 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.limit = limit
}

// Reset returns the bucket to empty and clears the high-water mark.
func (b *Bucket) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.used = 0
	b.high = 0
	b.refused = 0
}

// TryTakeN attempts to reserve each of ns in order. It returns the indexes that
// succeeded and a bool reporting whether every reservation was admitted. A
// failed reservation stops the sequence so the caller can retry the tail as a
// unit; successful reservations are kept, matching the all-or-nothing intent of
// a multi-blob ingest.
func (b *Bucket) TryTakeN(ns []int64) ([]int, bool) {
	out := make([]int, 0, len(ns))
	all := true
	for i, n := range ns {
		if !b.Take(n) {
			all = false
			// release the reservations we did make so a partial batch is atomic
			for _, j := range out {
				b.Release(ns[j])
			}
			return nil, false
		}
		out = append(out, i)
	}
	return out, all
}

// Remaining returns how many permits are still available given a limit and a
// usage counter, the pure-function form used by the ops page before it consults
// a live Bucket.
func Remaining(limit, used int) int {
	if used >= limit {
		return 0
	}
	return limit - used
}

// Ratio returns used/limit, guarding against a zero limit.
func Ratio(limit, used int) float64 {
	if limit <= 0 {
		return 0
	}
	return float64(used) / float64(limit)
}

// Percent returns 100 * Ratio.
func Percent(limit, used int) float64 { return Ratio(limit, used) * 100 }

// WouldExceed reports whether adding n more permits would cross the limit.
func WouldExceed(limit, used, n int) bool { return used+n > limit }

// Headroom returns the fraction of permits still free, between 0 and 1.
func Headroom(limit, used int) float64 {
	if limit <= 0 {
		return 0
	}
	return float64(Remaining(limit, used)) / float64(limit)
}
