package event

// FilterKind returns the events whose Kind matches kind.
func FilterKind(evs []Event, kind string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Kind == kind {
			out = append(out, ev)
		}
	}
	return out
}

// FilterErr returns the events that carry a non-empty Err field, the recent
// errors view shown on the ops page.
func FilterErr(evs []Event) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Err != "" {
			out = append(out, ev)
		}
	}
	return out
}

// FilterID returns the events that mention a specific blob.
func FilterID(evs []Event, id string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.ID == id {
			out = append(out, ev)
		}
	}
	return out
}

// Last returns the most recent event of a kind, if any.
func Last(evs []Event, kind string) (Event, bool) {
	for i := len(evs) - 1; i >= 0; i-- {
		if evs[i].Kind == kind {
			return evs[i], true
		}
	}
	return Event{}, false
}

// CountKind returns how many events have the given kind.
func CountKind(evs []Event, kind string) int {
	n := 0
	for _, ev := range evs {
		if ev.Kind == kind {
			n++
		}
	}
	return n
}
