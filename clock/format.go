package clock

import "time"

// Zone returns the CST fixed location shared by every clock implementation.
// Returning a pointer rather than a value keeps callers from accidentally
// mutating a shared location through reflection.
func Zone() *time.Location {
	return time.FixedZone("CST", int(Offset.Seconds()))
}

// Format renders t in the canonical second-resolution business layout. A zero
// time collapses to an empty string so that nullable columns stay empty rather
// than showing a sentinel epoch.
func Format(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(Zone()).Format("2006-01-02 15:04:05")
}

// Parse inverts Format. An empty input yields a zero time; any other input is
// interpreted in the CST zone so callers cannot smuggle in a UTC instant.
func Parse(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation("2006-01-02 15:04:05", s, Zone())
}

// Since returns the elapsed duration between now and t. Either operand being
// zero yields a zero duration, which protects callers from computing nonsense
// ages for rows that were never written.
func Since(now, t time.Time) time.Duration {
	if t.IsZero() || now.IsZero() {
		return 0
	}
	return now.Sub(t)
}

// AddSeconds moves t forward by sec seconds. A zero input is preserved so a
// caller can pass an unwritten timestamp through unchanged.
func AddSeconds(t time.Time, sec int) time.Time {
	if t.IsZero() || sec == 0 {
		return t
	}
	return t.Add(time.Duration(sec) * time.Second)
}

// AgeString returns a coarse human duration for display, e.g. "3m" or "2h".
func AgeString(d time.Duration) string {
	switch {
	case d <= 0:
		return "0s"
	case d < time.Minute:
		return d.Round(time.Second).String()
	case d < time.Hour:
		return d.Round(time.Minute).String()
	default:
		return d.Round(time.Hour).String()
	}
}
