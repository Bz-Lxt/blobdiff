package quota

// Remaining returns how many permits are still available.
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
func Percent(limit, used int) float64 {
	return Ratio(limit, used) * 100
}

// WouldExceed reports whether adding n more permits would cross the limit.
func WouldExceed(limit, used, n int) bool {
	return used+n > limit
}

// Headroom returns the fraction of permits still free, between 0 and 1.
func Headroom(limit, used int) float64 {
	if limit <= 0 {
		return 0
	}
	return float64(Remaining(limit, used)) / float64(limit)
}
