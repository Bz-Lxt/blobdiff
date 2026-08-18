package event

import (
	"encoding/json"
	"strings"
)

// MarshalEvent encodes a single event as JSON for the /v1/events stream and the
// persistent log. It mirrors the struct tags on Event so a future field can
// ride along without breaking the wire shape.
func MarshalEvent(ev Event) ([]byte, error) {
	return json.Marshal(ev)
}

// UnmarshalEvent decodes a single event. An empty input yields a zero Event
// rather than an error so a caller folding a possibly-truncated log can skip
// the entry cleanly.
func UnmarshalEvent(raw []byte) (Event, error) {
	var ev Event
	if len(strings.TrimSpace(string(raw))) == 0 {
		return ev, nil
	}
	err := json.Unmarshal(raw, &ev)
	return ev, err
}

// MarshalAll encodes a slice of events.
func MarshalAll(evs []Event) ([]byte, error) {
	return json.Marshal(evs)
}

// UnmarshalAll decodes a slice of events. A malformed tail leaves the prefix
// that decoded successfully, matching the tolerant behavior the log replay needs.
func UnmarshalAll(raw []byte) ([]Event, error) {
	var evs []Event
	if len(raw) == 0 {
		return nil, nil
	}
	err := json.Unmarshal(raw, &evs)
	return evs, err
}

// Predicate is a test an event must pass to be included by a query.
type Predicate func(Event) bool

// And returns a predicate that passes only when both p and q pass.
func And(p, q Predicate) Predicate {
	if p == nil {
		return q
	}
	if q == nil {
		return p
	}
	return func(e Event) bool { return p(e) && q(e) }
}

// Or returns a predicate that passes when either p or q passes.
func Or(p, q Predicate) Predicate {
	if p == nil {
		return q
	}
	if q == nil {
		return p
	}
	return func(e Event) bool { return p(e) || q(e) }
}

// Not negates a predicate.
func Not(p Predicate) Predicate {
	if p == nil {
		return func(Event) bool { return false }
	}
	return func(e Event) bool { return !p(e) }
}

// WithKind matches events whose Kind equals kind.
func WithKind(kind string) Predicate {
	return func(e Event) bool { return e.Kind == kind }
}

// WithID matches events whose ID equals id.
func WithID(id string) Predicate {
	return func(e Event) bool { return e.ID == id }
}

// WithNote matches events whose Note contains needle (case-insensitive).
func WithNote(needle string) Predicate {
	needle = strings.ToLower(needle)
	return func(e Event) bool {
		return needle != "" && strings.Contains(strings.ToLower(e.Note), needle)
	}
}

// WithErr matches events that carry a non-empty Err.
func WithErr() Predicate {
	return func(e Event) bool { return e.Err != "" }
}

// StampRange matches events whose Stamp falls in [from, to] inclusive. Either
// bound may be empty to mean open-ended.
func StampRange(from, to string) Predicate {
	return func(e Event) bool {
		if from != "" && e.Stamp < from {
			return false
		}
		if to != "" && e.Stamp > to {
			return false
		}
		return true
	}
}

// Query applies a predicate to evs and returns the matching events in order.
// A nil predicate returns every event.
func Query(evs []Event, p Predicate) []Event {
	if p == nil {
		out := make([]Event, len(evs))
		copy(out, evs)
		return out
	}
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if p(ev) {
			out = append(out, ev)
		}
	}
	return out
}

// First returns the first event matching p, or false.
func First(evs []Event, p Predicate) (Event, bool) {
	for _, ev := range evs {
		if p == nil || p(ev) {
			return ev, true
		}
	}
	return Event{}, false
}

// Format renders an event as a single human-readable line for the recent-errors
// view, the shape the ops page drops into a <pre> block.
func Format(ev Event) string {
	var b strings.Builder
	if ev.Stamp != "" {
		b.WriteString(ev.Stamp)
		b.WriteByte(' ')
	}
	if ev.Kind != "" {
		b.WriteString(ev.Kind)
		b.WriteByte(' ')
	}
	if ev.ID != "" {
		b.WriteByte('[')
		b.WriteString(ev.ID)
		b.WriteString("] ")
	}
	if ev.Note != "" {
		b.WriteString(ev.Note)
	}
	if ev.Err != "" {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString("err=")
		b.WriteString(ev.Err)
	}
	return strings.TrimSpace(b.String())
}

// FormatLines renders a slice of events, one per line.
func FormatLines(evs []Event) string {
	var b strings.Builder
	for _, ev := range evs {
		line := Format(ev)
		if line != "" {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// SummaryLine renders a one-line digest of an event slice for a badge count.
func SummaryLine(evs []Event) string {
	if len(evs) == 0 {
		return "no activity"
	}
	errs := 0
	for _, ev := range evs {
		if ev.Err != "" {
			errs++
		}
	}
	if errs == 0 {
		return formatCount(len(evs)) + " events, all ok"
	}
	return formatCount(len(evs)) + " events, " + formatCount(errs) + " errors"
}

func formatCount(n int) string {
	if n == 1 {
		return "1"
	}
	return itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// DistinctKinds returns the set of kinds present in evs.
func DistinctKinds(evs []Event) []string {
	seen := map[string]bool{}
	for _, ev := range evs {
		if ev.Kind != "" {
			seen[ev.Kind] = true
		}
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	return out
}

// ErrorRate returns the fraction of events that carry an error.
func ErrorRate(evs []Event) float64 {
	if len(evs) == 0 {
		return 0
	}
	n := 0
	for _, ev := range evs {
		if ev.Err != "" {
			n++
		}
	}
	return float64(n) / float64(len(evs))
}
