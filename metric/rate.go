package metric

// Ratio returns ok/all, guarding against a zero denominator.
func Ratio(ok, all int64) float64 {
	if all <= 0 {
		return 0
	}
	return float64(ok) / float64(all)
}

// Percent returns 100 * Ratio.
func Percent(ok, all int64) float64 {
	return Ratio(ok, all) * 100
}

// Delta returns the difference between two counter snapshots for one name.
func Delta(prev, cur map[string]int64, name string) int64 {
	return cur[name] - prev[name]
}

// Sum folds every value in a snapshot.
func Sum(snap map[string]int64) int64 {
	var n int64
	for _, v := range snap {
		n += v
	}
	return n
}

// MaxOf returns the largest value among the named counters, or zero.
func MaxOf(snap map[string]int64, names ...string) int64 {
	var m int64
	for _, n := range names {
		if v := snap[n]; v > m {
			m = v
		}
	}
	return m
}
