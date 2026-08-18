package clock

import "time"

// Sortable converts a formatted timestamp back into a value that orders the
// same way the string would under byte comparison. It is useful when an index
// stores the formatted form but callers need a real time for arithmetic.
func Sortable(s string) time.Time {
	t, err := Parse(s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// Between reports whether t falls inside the [from, to] interval. Open ends are
// expressed as zero values; a zero time on either side removes that bound.
func Between(t, from, to time.Time) bool {
	if t.IsZero() {
		return false
	}
	if !from.IsZero() && t.Before(from) {
		return false
	}
	if !to.IsZero() && t.After(to) {
		return false
	}
	return true
}

// Min returns the earlier of two non-zero times. If exactly one is zero the
// other is returned; if both are zero the zero value is returned.
func Min(a, b time.Time) time.Time {
	if a.IsZero() {
		return b
	}
	if b.IsZero() {
		return a
	}
	if a.Before(b) {
		return a
	}
	return b
}

// Max returns the later of two non-zero times with the same zero rules as Min.
func Max(a, b time.Time) time.Time {
	if a.IsZero() {
		return b
	}
	if b.IsZero() {
		return a
	}
	if a.After(b) {
		return a
	}
	return b
}

// DayBucket floors t to the start of its CST day. The list view groups recent
// activity by day bucket so the ops page can show per-day rollups.
func DayBucket(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(Zone()).Format("2006-01-02")
}

// SameDay reports whether two timestamps share the same CST calendar day.
func SameDay(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return false
	}
	return DayBucket(a) == DayBucket(b)
}
