package idgen

import (
	"fmt"
	"sync/atomic"

	"github.com/Bz-Lxt/blobdiff/clock"
	"github.com/Bz-Lxt/blobdiff/digest"
)

var seq uint64

// Next returns a fresh opaque identifier derived from a prefix, the current
// business timestamp and a process-wide counter. The SHA-256 fold guarantees
// that identifiers are unique without leaking the counter value itself.
func Next(prefix string, clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	n := atomic.AddUint64(&seq, 1)
	raw := fmt.Sprintf("%s|%s|%d", prefix, clock.Format(clk.Now()), n)
	return digest.SumString(raw)
}

// Short returns the first n characters of id for compact display.
func Short(id string, n int) string {
	if n <= 0 {
		n = 16
	}
	return digest.Short(id, n)
}

// Named returns an identifier that includes a caller-chosen label, used for
// blob names that carry a human hint next to the opaque suffix.
func Named(prefix, label string, clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	n := atomic.AddUint64(&seq, 1)
	raw := fmt.Sprintf("%s|%s|%s|%d", prefix, label, clock.Format(clk.Now()), n)
	return digest.SumString(raw)
}

// Stamp returns an identifier whose only input is the timestamp, for cases
// where the caller needs a deterministic value rather than a unique one.
func Stamp(clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	return digest.SumString(clock.Format(clk.Now()))
}
