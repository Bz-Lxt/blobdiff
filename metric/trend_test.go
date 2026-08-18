package metric

import (
	"math"
	"testing"
)

func TestRateWindowObserveAndSamples(t *testing.T) {
	w := NewRateWindow(3)
	w.Observe(Sample{Stamp: 1, Value: 10})
	w.Observe(Sample{Stamp: 2, Value: 20})
	w.Observe(Sample{Stamp: 3, Value: 30})
	if got := w.Len(); got != 3 {
		t.Fatalf("Len = %d, want 3", got)
	}
	s := w.Samples()
	if len(s) != 3 || s[0].Value != 10 || s[2].Value != 30 {
		t.Fatalf("Samples order wrong: %+v", s)
	}
	if got := w.Total(); got != 60 {
		t.Fatalf("Total = %d, want 60", got)
	}
	if got := w.Span(); got != 2 {
		t.Fatalf("Span = %d, want 2", got)
	}
	if got := w.Rate(); got != 30 {
		t.Fatalf("Rate = %v, want 30", got)
	}
}

func TestRateWindowEviction(t *testing.T) {
	w := NewRateWindow(2)
	w.Observe(Sample{Stamp: 1, Value: 100})
	w.Observe(Sample{Stamp: 2, Value: 200})
	w.Observe(Sample{Stamp: 3, Value: 300})
	s := w.Samples()
	if len(s) != 2 {
		t.Fatalf("want 2 samples after eviction, got %d", len(s))
	}
	if s[0].Value != 200 || s[1].Value != 300 {
		t.Fatalf("oldest evicted wrong: %+v", s)
	}
}

func TestRateWindowDegenerateRate(t *testing.T) {
	w := NewRateWindow(4)
	w.Observe(Sample{Stamp: 5, Value: 7})
	if got := w.Rate(); got != 0 {
		t.Fatalf("single-sample rate should be 0, got %v", got)
	}
	if got := w.Span(); got != 0 {
		t.Fatalf("single-sample span should be 0, got %v", got)
	}
	w.Reset()
	if w.Len() != 0 {
		t.Fatalf("Len after Reset = %d", w.Len())
	}
}

func TestEwmaSeedsAndDecays(t *testing.T) {
	e := NewEwma(0.5)
	first := e.Update(100)
	if first != 100 {
		t.Fatalf("seed value = %v, want 100", first)
	}
	cur := e.Update(0)
	if cur < 50 || cur >= 100 {
		t.Fatalf("after one decay want ~50, got %v", cur)
	}
	for i := 0; i < 40; i++ {
		e.Update(0)
	}
	if got := e.Value(); got > 0.0001 {
		t.Fatalf("Ewma should converge to 0, got %v", got)
	}
	e.Reset()
	if e.Value() != 0 {
		t.Fatalf("Reset did not clear value")
	}
}

func TestEwmaAlphaCoercion(t *testing.T) {
	e := NewEwma(0)
	if got := e.Alpha(); got != 0.5 {
		t.Fatalf("coerced alpha = %v, want 0.5", got)
	}
	e2 := NewEwma(2)
	if got := e2.Alpha(); got != 0.5 {
		t.Fatalf("coerced alpha = %v, want 0.5", got)
	}
}

func TestPercentileBasic(t *testing.T) {
	v := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if got := Percentile(v, 0); got != 1 {
		t.Fatalf("p0 = %v, want 1", got)
	}
	if got := Percentile(v, 100); got != 10 {
		t.Fatalf("p100 = %v, want 10", got)
	}
	if got := Median(v); got < 4 || got > 6 {
		t.Fatalf("median = %v, want 4..6", got)
	}
	if got := Min(v); got != 1 {
		t.Fatalf("Min = %v", got)
	}
	if got := Max(v); got != 10 {
		t.Fatalf("Max = %v", got)
	}
	if got := Mean(v); got != 5.5 {
		t.Fatalf("Mean = %v, want 5.5", got)
	}
}

func TestPercentileClampsAndEmpty(t *testing.T) {
	if got := Percentile(nil, 50); got != 0 {
		t.Fatalf("empty percentile = %v, want 0", got)
	}
	if got := Percentile([]float64{4, 1, 3}, 200); got != 4 {
		t.Fatalf("clamped p200 = %v, want 4", got)
	}
	if got := Percentile([]float64{4, 1, 3}, -5); got != 1 {
		t.Fatalf("clamped p-5 = %v, want 1", got)
	}
}

func TestClassifyTrend(t *testing.T) {
	if got := Classify([]float64{1, 2, 3, 4}, 0.01); got != TrendRising {
		t.Fatalf("rising trend = %v", got)
	}
	if got := Classify([]float64{4, 3, 2, 1}, 0.01); got != TrendFalling {
		t.Fatalf("falling trend = %v", got)
	}
	if got := Classify([]float64{2, 2, 2, 2}, 0.01); got != TrendFlat {
		t.Fatalf("flat trend = %v", got)
	}
	if got := Classify([]float64{1}, 0.01); got != TrendFlat {
		t.Fatalf("short trend = %v", got)
	}
	if TrendRising.String() != "rising" || TrendFalling.String() != "falling" || TrendFlat.String() != "flat" {
		t.Fatalf("trend string labels wrong")
	}
}

func TestDiffAndCrossover(t *testing.T) {
	d := Diff([]float64{1, 3, 6})
	if len(d) != 2 || d[0] != 2 || d[1] != 3 {
		t.Fatalf("Diff = %+v", d)
	}
	if Diff(nil) != nil {
		t.Fatalf("Diff(nil) should be nil")
	}
	a := []float64{1, 5}
	b := []float64{2, 4}
	if !Crossover(a, b) {
		t.Fatalf("a should cross above b at last step")
	}
	if Crossover(a, []float64{1}) {
		t.Fatalf("mismatched length should not cross")
	}
}

func TestRatioGuards(t *testing.T) {
	if got := Ratio(5, 0); got != 0 {
		t.Fatalf("Ratio zero denom = %v", got)
	}
	if got := Percent(1, 4); math.Abs(got-25) > 0.001 {
		t.Fatalf("Percent = %v, want 25", got)
	}
	snap := map[string]int64{"a": 3, "b": 5}
	if got := Delta(snap, map[string]int64{"a": 7, "b": 5}, "a"); got != 4 {
		t.Fatalf("Delta = %d", got)
	}
	if got := Sum(snap); got != 8 {
		t.Fatalf("Sum = %d", got)
	}
	if got := MaxOf(snap, "a", "b", "c"); got != 5 {
		t.Fatalf("MaxOf = %d", got)
	}
}
