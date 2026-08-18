package cursor

import (
	"testing"

	"github.com/Bz-Lxt/blobdiff/types"
)

func TestScanChunksContiguous(t *testing.T) {
	chunks := []types.Chunk{
		{Ord: 0, Strong: "a", Size: 4},
		{Ord: 1, Strong: "b", Size: 4},
		{Ord: 2, Strong: "c", Size: 8},
		{Ord: 3, Strong: "d", Size: 8},
	}
	// shuffle order to prove the scan sorts
	chunks[0], chunks[2] = chunks[2], chunks[0]
	s := ScanChunks(chunks)
	if !s.Contiguous() {
		t.Fatalf("expected contiguous, gaps=%+v", s.Gaps)
	}
	if s.Count != 4 || s.MinOrd != 0 || s.MaxOrd != 3 {
		t.Fatalf("bounds wrong: %+v", s)
	}
	if s.Distinct != 4 {
		t.Fatalf("Distinct = %d", s.Distinct)
	}
	if s.HasGaps() {
		t.Fatalf("HasGaps should be false")
	}
	if s.MissingCount() != 0 {
		t.Fatalf("MissingCount = %d", s.MissingCount())
	}
	if got := s.Progress(); got != 1 {
		t.Fatalf("Progress = %v, want 1", got)
	}
	if s.RunCount() != 2 {
		t.Fatalf("RunCount = %d, want 2", s.RunCount())
	}
	best := s.LargestRun()
	if best.Len != 2 {
		t.Fatalf("LargestRun.Len = %d, want 2", best.Len)
	}
}

func TestScanChunksWithGaps(t *testing.T) {
	chunks := []types.Chunk{
		{Ord: 0, Strong: "a", Size: 4},
		{Ord: 1, Strong: "b", Size: 4},
		{Ord: 4, Strong: "c", Size: 4},
		{Ord: 5, Strong: "d", Size: 4},
	}
	s := ScanChunks(chunks)
	if !s.HasGaps() {
		t.Fatalf("expected gaps")
	}
	if s.MissingCount() != 2 {
		t.Fatalf("MissingCount = %d, want 2", s.MissingCount())
	}
	if len(s.Gaps) != 1 || s.Gaps[0].From != 2 || s.Gaps[0].To != 3 {
		t.Fatalf("Gaps = %+v", s.Gaps)
	}
	if got := s.Progress(); got < 0.65 || got > 0.67 {
		t.Fatalf("Progress = %v, want ~0.667", got)
	}
	if s.Contiguous() {
		t.Fatalf("should not be contiguous")
	}
}

func TestScanChunksEmpty(t *testing.T) {
	s := ScanChunks(nil)
	if s.Count != 0 || s.Contiguous() {
		t.Fatalf("empty scan should be zero and non-contiguous")
	}
	if s.Progress() != 0 {
		t.Fatalf("empty Progress = %v", s.Progress())
	}
}

func TestScanChunksRunsBySize(t *testing.T) {
	chunks := []types.Chunk{
		{Ord: 0, Size: 4},
		{Ord: 1, Size: 4},
		{Ord: 2, Size: 4},
		{Ord: 3, Size: 8},
	}
	s := ScanChunks(chunks)
	if s.RunCount() != 2 {
		t.Fatalf("RunCount = %d, want 2", s.RunCount())
	}
	best := s.LargestRun()
	if best.Len != 3 || best.Size != 4 {
		t.Fatalf("LargestRun = %+v, want len3 size4", best)
	}
}

func TestSizeHistogram(t *testing.T) {
	chunks := []types.Chunk{{Size: 4}, {Size: 4}, {Size: 8}}
	hist := ScanChunks(chunks).SizeHistogram(chunks)
	if hist[4] != 2 || hist[8] != 1 {
		t.Fatalf("histogram = %+v", hist)
	}
}

func TestWatermark(t *testing.T) {
	var w Watermark
	w.Observe(3)
	w.Observe(7)
	w.Observe(5)
	if w.Mark() != 7 {
		t.Fatalf("Mark = %d", w.Mark())
	}
	if w.LagOf(5) != 2 {
		t.Fatalf("LagOf(5) = %d", w.LagOf(5))
	}
	if !w.IsHead(7) {
		t.Fatalf("IsHead(7) should be true")
	}
	if w.IsHead(5) {
		t.Fatalf("IsHead(5) should be false")
	}
	w.Reset()
	if w.Mark() != 0 || w.LagOf(5) != 0 {
		t.Fatalf("after Reset Mark/LagOf wrong")
	}
}

func TestLagOfAndStale(t *testing.T) {
	blobs := []types.Blob{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	lags := LagOf(blobs, func(b types.Blob) int {
		switch b.Name {
		case "a":
			return 5
		case "b":
			return 5
		default:
			return 2
		}
	})
	if MaxLag(lags) != 3 {
		t.Fatalf("MaxLag = %d", MaxLag(lags))
	}
	if FreshCount(lags) != 2 {
		t.Fatalf("FreshCount = %d", FreshCount(lags))
	}
	stale := StaleNames(lags)
	if len(stale) != 1 || stale[0] != "c" {
		t.Fatalf("StaleNames = %+v", stale)
	}
	sorted := SortByLag(lags)
	if sorted[0].Name != "c" {
		t.Fatalf("SortByLag[0] = %+v", sorted[0])
	}
}

func TestGroupAndHistogram(t *testing.T) {
	chunks := []types.Chunk{{Size: 4, Strong: "a"}, {Size: 4, Strong: "b"}, {Size: 8, Strong: "c"}}
	g := GroupBySize(chunks)
	if len(g[4]) != 2 || len(g[8]) != 1 {
		t.Fatalf("GroupBySize = %+v", g)
	}
	h := Histogram(chunks)
	if h[4] != 2 || h[8] != 1 {
		t.Fatalf("Histogram = %+v", h)
	}
	if MaxSize(chunks) != 8 || MinSize(chunks) != 4 {
		t.Fatalf("min/max wrong")
	}
	if TotalSize(chunks) != 16 {
		t.Fatalf("TotalSize = %d", TotalSize(chunks))
	}
	if DistinctStrongs(chunks) != 3 {
		t.Fatalf("DistinctStrongs = %d", DistinctStrongs(chunks))
	}
}
