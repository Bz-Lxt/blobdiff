package event

// KindOf returns the kind of an event for grouping.
func KindOf(ev Event) string { return ev.Kind }

// IsErr reports whether an event records a failure.
func IsErr(ev Event) bool { return ev.Err != "" }

// Note returns the note, or the empty string.
func Note(ev Event) string { return ev.Note }

// StampOf returns the timestamp of an event.
func StampOf(ev Event) string { return ev.Stamp }

// GroupByKind buckets events by kind.
func GroupByKind(evs []Event) map[string][]Event {
	out := map[string][]Event{}
	for _, ev := range evs {
		out[ev.Kind] = append(out[ev.Kind], ev)
	}
	return out
}

// Recent returns the last n events, or all if n <= 0.
func Recent(evs []Event, n int) []Event {
	if n <= 0 || n >= len(evs) {
		out := make([]Event, len(evs))
		copy(out, evs)
		return out
	}
	start := len(evs) - n
	out := make([]Event, n)
	copy(out, evs[start:])
	return out
}
