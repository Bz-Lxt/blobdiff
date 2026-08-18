package metric

import "sort"

// Sample is one timestamped observation folded into a rate window. Stamp is a
// monotonically increasing logical clock (engine sequence number or epoch
// seconds) rather than wall time, so a rate window stays well-defined even when
// the supplied business clock is frozen.
type Sample struct {
	Stamp int64
	Value int64
}

// RateWindow is a fixed-capacity sliding window of observations used to derive
// a short-term throughput estimate for the ops page. It keeps the most recent
// samples and drops the oldest once full, the shape a streaming rate needs so
// memory stays bounded across a long-running process.
type RateWindow struct {
	cap  int
	buf  []Sample
	head int
	full bool
}

// NewRateWindow returns a window holding up to cap samples. A non-positive cap
// is coerced to a small default so a misconfigured ops page never allocates an
// unbounded buffer.
func NewRateWindow(cap int) *RateWindow {
	if cap < 2 {
		cap = 16
	}
	return &RateWindow{cap: cap, buf: make([]Sample, 0, cap)}
}

// Observe appends a sample, evicting the oldest when the ring is full. Samples
// older than the current head are still accepted so a caller replaying history
// can seed a warm window; the window orders by insertion, not by stamp, which
// keeps the eviction policy a simple ring.
func (w *RateWindow) Observe(s Sample) {
	if !w.full {
		w.buf = append(w.buf, s)
		if len(w.buf) == w.cap {
			w.full = true
		}
		return
	}
	w.buf[w.head] = s
	w.head = (w.head + 1) % w.cap
}

// Samples returns the observations in chronological order, oldest first.
func (w *RateWindow) Samples() []Sample {
	if !w.full {
		out := make([]Sample, len(w.buf))
		copy(out, w.buf)
		return out
	}
	out := make([]Sample, 0, w.cap)
	out = append(out, w.buf[w.head:]...)
	out = append(out, w.buf[:w.head]...)
	return out
}

// Len returns the number of stored samples.
func (w *RateWindow) Len() int { return len(w.buf) }

// Cap returns the window capacity.
func (w *RateWindow) Cap() int { return w.cap }

// Reset empties the window.
func (w *RateWindow) Reset() {
	w.buf = w.buf[:0]
	w.head = 0
	w.full = false
}

// Total returns the sum of every observed value.
func (w *RateWindow) Total() int64 {
	var n int64
	for _, s := range w.buf {
		n += s.Value
	}
	return n
}

// Span returns the distance between the oldest and newest stamp. A zero span
// means a degenerate window (one sample or identical stamps) and the caller
// should treat the derived rate as undefined.
func (w *RateWindow) Span() int64 {
	if len(w.buf) < 2 {
		return 0
	}
	lo, hi := w.buf[0].Stamp, w.buf[0].Stamp
	for _, s := range w.buf[1:] {
		if s.Stamp < lo {
			lo = s.Stamp
		}
		if s.Stamp > hi {
			hi = s.Stamp
		}
	}
	return hi - lo
}

// Rate returns the average value per stamp unit across the window. It is the
// coarse throughput the ops page surfaces; callers that need a smoothed value
// should layer an Ewma on top.
func (w *RateWindow) Rate() float64 {
	span := w.Span()
	if span <= 0 {
		return 0
	}
	return float64(w.Total()) / float64(span)
}

// Ewma is an exponentially weighted moving average. It decays the influence of
// older observations so a sudden burst or a stall is reflected quickly while
// brief noise is dampened. Alpha is the weight given to the newest sample and
// must fall in (0, 1].
type Ewma struct {
	alpha float64
	value float64
	seen  bool
}

// NewEwma returns an Ewma with smoothing factor alpha. An out-of-range alpha is
// coerced to 0.5, the midpoint between jittery and sluggish.
func NewEwma(alpha float64) *Ewma {
	if alpha <= 0 || alpha > 1 {
		alpha = 0.5
	}
	return &Ewma{alpha: alpha}
}

// Update folds x into the average. The first observation seeds the value so the
// average is not dragged toward zero before enough samples accumulate.
func (e *Ewma) Update(x float64) float64 {
	if !e.seen {
		e.value = x
		e.seen = true
		return e.value
	}
	e.value = e.alpha*x + (1-e.alpha)*e.value
	return e.value
}

// Value returns the current smoothed average, or zero before any update.
func (e *Ewma) Value() float64 { return e.value }

// Reset returns the average to its unseeded state.
func (e *Ewma) Reset() { e.value = 0; e.seen = false }

// Alpha returns the configured smoothing factor.
func (e *Ewma) Alpha() float64 { return e.alpha }

// Percentile returns the value below which pct percent of the samples fall. It
// allocates a sorted copy so the input order is preserved. pct is clamped to
// [0, 100]; an empty input returns zero.
func Percentile(values []float64, pct float64) float64 {
	if len(values) == 0 {
		return 0
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	tmp := make([]float64, len(values))
	copy(tmp, values)
	sort.Float64s(tmp)
	if pct == 0 {
		return tmp[0]
	}
	if pct == 100 {
		return tmp[len(tmp)-1]
	}
	// nearest-rank: rank = ceil(pct/100 * N)
	rank := int((pct/100)*float64(len(tmp)) + 0.9999999)
	if rank < 1 {
		rank = 1
	}
	if rank > len(tmp) {
		rank = len(tmp)
	}
	return tmp[rank-1]
}

// Median is the 50th percentile convenience.
func Median(values []float64) float64 { return Percentile(values, 50) }

// Min returns the smallest value, or zero when empty.
func Min(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	m := values[0]
	for _, v := range values[1:] {
		if v < m {
			m = v
		}
	}
	return m
}

// Max returns the largest value, or zero when empty.
func Max(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	m := values[0]
	for _, v := range values[1:] {
		if v > m {
			m = v
		}
	}
	return m
}

// Mean returns the arithmetic mean, or zero for an empty input.
func Mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// Trend summarizes how a sequence of values is moving. Rising means later
// samples exceed earlier ones; Falling means the opposite; Flat means the mean
// of the first half equals the mean of the second half within epsilon.
type Trend int

const (
	TrendFlat Trend = iota
	TrendRising
	TrendFalling
)

// String returns a stable label for the trend, used by the ops page badges.
func (t Trend) String() string {
	switch t {
	case TrendRising:
		return "rising"
	case TrendFalling:
		return "falling"
	default:
		return "flat"
	}
}

// Classify splits values into first and second halves and compares their means.
// A window shorter than two samples is flat by definition; an epsilon of zero
// still classifies strictly unequal halves correctly.
func Classify(values []float64, epsilon float64) Trend {
	if len(values) < 2 {
		return TrendFlat
	}
	mid := len(values) / 2
	first := Mean(values[:mid])
	second := Mean(values[mid:])
	if second > first+epsilon {
		return TrendRising
	}
	if first > second+epsilon {
		return TrendFalling
	}
	return TrendFlat
}

// Diff returns the per-step deltas of a sequence: out[i] = values[i+1] -
// values[i]. An input shorter than two samples yields nil.
func Diff(values []float64) []float64 {
	if len(values) < 2 {
		return nil
	}
	out := make([]float64, 0, len(values)-1)
	for i := 1; i < len(values); i++ {
		out = append(out, values[i]-values[i-1])
	}
	return out
}

// Crossover reports whether a crosses above b at the last step. Both slices must
// share length; the function returns false otherwise. It is the signal the ops
// page uses to flag that one counter has overtaken another.
func Crossover(a, b []float64) bool {
	n := len(a)
	if n != len(b) || n < 2 {
		return false
	}
	return a[n-1] > b[n-1] && a[n-2] <= b[n-2]
}
