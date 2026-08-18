package cursor

import (
	"sort"

	"github.com/Bz-Lxt/blobdiff/types"
)

// Scan walks a manifest's chunks in ordinal order and reports the structure of
// the run. It is the read-side companion to Group: where Group buckets chunks
// for display, Scan detects the gaps, runs and boundaries that tell an operator
// whether a blob was ingested in one pass or stitched together over time.
type Scan struct {
	Count    int
	MinOrd   int
	MaxOrd   int
	Gaps     []Gap
	Runs     []Run
	Distinct int
}

// Gap is a missing ordinal range inside [MinOrd, MaxOrd]. A blob whose chunks
// were partially applied has gaps where the copy source was unavailable.
type Gap struct {
	From int
	To   int
}

// Run is a maximal contiguous run of chunks with the same byte size, the unit
// the detail view collapses into a single row.
type Run struct {
	Ord  int
	Len  int
	Size int
}

// ScanChunks builds a Scan from a manifest. Chunks need not be sorted; the
// scan sorts a copy so the input order is preserved for the caller.
func ScanChunks(chunks []types.Chunk) Scan {
	if len(chunks) == 0 {
		return Scan{}
	}
	tmp := make([]types.Chunk, len(chunks))
	copy(tmp, chunks)
	sort.Slice(tmp, func(i, j int) bool { return tmp[i].Ord < tmp[j].Ord })
	s := Scan{Count: len(tmp), MinOrd: tmp[0].Ord, MaxOrd: tmp[len(tmp)-1].Ord}
	seen := map[string]bool{}
	for _, c := range tmp {
		if c.Strong != "" {
			seen[c.Strong] = true
		}
	}
	s.Distinct = len(seen)
	// gap detection: any ordinal between MinOrd and MaxOrd not present is a gap
	present := map[int]bool{}
	for _, c := range tmp {
		present[c.Ord] = true
	}
	for o := s.MinOrd; o <= s.MaxOrd; o++ {
		if present[o] {
			continue
		}
		// start or extend a gap
		if len(s.Gaps) > 0 {
			last := &s.Gaps[len(s.Gaps)-1]
			if o == last.To+1 {
				last.To = o
				continue
			}
		}
		s.Gaps = append(s.Gaps, Gap{From: o, To: o})
	}
	// run-length encoding by size
	var cur Run
	for i, c := range tmp {
		if i == 0 {
			cur = Run{Ord: c.Ord, Len: 1, Size: c.Size}
			continue
		}
		if c.Size == cur.Size {
			cur.Len++
			continue
		}
		s.Runs = append(s.Runs, cur)
		cur = Run{Ord: c.Ord, Len: 1, Size: c.Size}
	}
	s.Runs = append(s.Runs, cur)
	return s
}

// HasGaps reports whether the manifest is missing any ordinal in its range.
func (s Scan) HasGaps() bool { return len(s.Gaps) > 0 }

// MissingCount returns how many ordinals are absent between MinOrd and MaxOrd.
func (s Scan) MissingCount() int {
	n := 0
	for _, g := range s.Gaps {
		n += g.To - g.From + 1
	}
	return n
}

// Contiguous reports whether the manifest is one unbroken run of ordinals.
func (s Scan) Contiguous() bool { return !s.HasGaps() && s.Count > 0 }

// Progress returns the fraction of the ordinal range that is present. A blob
// with gaps scores below one, which the ops page renders as a partial bar.
func (s Scan) Progress() float64 {
	span := s.MaxOrd - s.MinOrd + 1
	if span <= 0 {
		return 0
	}
	return float64(s.Count) / float64(span)
}

// LargestRun returns the run with the most chunks, or a zero Run when empty.
func (s Scan) LargestRun() Run {
	var best Run
	for _, r := range s.Runs {
		if r.Len > best.Len {
			best = r
		}
	}
	return best
}

// RunCount returns the number of distinct size runs.
func (s Scan) RunCount() int { return len(s.Runs) }

// SizeHistogram counts how many chunks fall at each byte size.
func (s Scan) SizeHistogram(chunks []types.Chunk) map[int]int {
	out := map[int]int{}
	for _, c := range chunks {
		out[c.Size]++
	}
	return out
}

// Watermark tracks a moving high-water mark over a sequence of ordinals, used
// by the rolling-series view to draw the lag frontier.
type Watermark struct {
	mark int
	seen bool
}

// Observe advances the watermark when o exceeds the current mark.
func (w *Watermark) Observe(o int) {
	if !w.seen || o > w.mark {
		w.mark = o
	}
	w.seen = true
}

// Mark returns the highest ordinal observed, or zero before any observation.
func (w *Watermark) Mark() int { return w.mark }

// Reset returns the watermark to its unseeded state.
func (w *Watermark) Reset() { w.mark = 0; w.seen = false }

// LagOf reports how far behind the watermark an ordinal is. A negative lag
// means the ordinal is ahead of the watermark, which can only happen when the
// caller feeds a newer mark after an older observation.
func (w *Watermark) LagOf(o int) int {
	if !w.seen {
		return 0
	}
	return w.mark - o
}

// IsHead reports whether o equals the current watermark.
func (w *Watermark) IsHead(o int) bool { return w.seen && w.mark == o }
