package clock

import (
	"sync"
	"time"
)

// Offset is the GMT+8 shift used by the default Beijing clock. It is exported so
// callers that build their own formatters can pin to the same zone without
// importing a private constant.
const Offset = 8 * time.Hour

// Clock abstracts the wall clock so tests can inject deterministic time. The
// business never formats a UTC instant; every recorded timestamp originates
// from a Clock so the timezone rule has exactly one place to live.
type Clock interface {
	Now() time.Time
}

// Beijing is the default Clock. Now returns the current instant pinned to the
// CST fixed zone and truncated to whole seconds so that a second-resolution
// storage column round-trips without ambiguity.
type Beijing struct{}

func (Beijing) Now() time.Time {
	return time.Now().In(time.FixedZone("CST", int(Offset.Seconds()))).Truncate(time.Second)
}

// Fixed returns a Clock that always reports the same instant. It is the basis
// for most test doubles.
type Fixed struct{ T time.Time }

func (f Fixed) Now() time.Time { return f.T.In(Zone()) }

// Step is a Clock that advances by a fixed duration on every call. Each call
// returns the current value and then moves the cursor forward, which makes a
// sequence of writes produce strictly increasing timestamps.
type Step struct {
	mu   sync.Mutex
	next time.Time
	step time.Duration
}

// NewStep returns a Step clock starting at start and advancing by step on each
// call. A non-positive step is coerced to one second so the clock can never go
// backwards or stand still by accident.
func NewStep(start time.Time, step time.Duration) *Step {
	if step <= 0 {
		step = time.Second
	}
	return &Step{next: start.In(Zone()), step: step}
}

func (s *Step) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.next
	s.next = s.next.Add(s.step)
	return cur
}

// Reset moves the cursor back to t. Tests use this to re-run a scenario from a
// known instant without reallocating the clock.
func (s *Step) Reset(t time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next = t.In(Zone())
}

// Advance skips the cursor forward by d without producing an intermediate Now.
func (s *Step) Advance(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next = s.next.Add(d)
}
