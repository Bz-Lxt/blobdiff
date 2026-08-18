package cursor

import "github.com/Bz-Lxt/blobdiff/types"

// Lag describes how far a blob's manifest is from the current head of a
// rolling series, used by the ops page to flag stale rows.
type Lag struct {
	Name   string
	Behind int
}

// LagOf computes the lag for each blob relative to the maximum ordinal seen
// across a set of manifests. A blob whose largest ordinal equals the global
// max has lag zero.
func LagOf(blobs []types.Blob, maxOrd func(types.Blob) int) []Lag {
	if len(blobs) == 0 {
		return nil
	}
	maxAll := 0
	ords := make([]int, len(blobs))
	for i, b := range blobs {
		o := maxOrd(b)
		ords[i] = o
		if o > maxAll {
			maxAll = o
		}
	}
	out := make([]Lag, len(blobs))
	for i, b := range blobs {
		out[i] = Lag{Name: b.Name, Behind: maxAll - ords[i]}
	}
	return out
}

// MaxLag returns the largest Behind value, or zero when empty.
func MaxLag(lags []Lag) int {
	m := 0
	for _, l := range lags {
		if l.Behind > m {
			m = l.Behind
		}
	}
	return m
}

// StaleNames returns the names of blobs whose lag is strictly positive.
func StaleNames(lags []Lag) []string {
	var out []string
	for _, l := range lags {
		if l.Behind > 0 {
			out = append(out, l.Name)
		}
	}
	return out
}

// FreshCount returns how many blobs have zero lag.
func FreshCount(lags []Lag) int {
	n := 0
	for _, l := range lags {
		if l.Behind == 0 {
			n++
		}
	}
	return n
}

// SortByLag returns a copy of lags sorted by Behind descending.
func SortByLag(lags []Lag) []Lag {
	out := make([]Lag, len(lags))
	copy(out, lags)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Behind > out[j-1].Behind; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
