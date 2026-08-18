package clock

import (
	"testing"
	"time"
)

func TestBeijingZone(t *testing.T) {
	b := Beijing{}
	now := b.Now()
	if now.Location().String() != "CST" {
		t.Fatalf("zone %s", now.Location())
	}
	// Beijing is GMT+8
	_, off := now.Zone()
	if off != 8*3600 {
		t.Fatalf("offset %d", off)
	}
}

func TestFixed(t *testing.T) {
	ts := time.Date(2026, 8, 19, 10, 0, 0, 0, Zone())
	f := Fixed{T: ts}
	if !f.Now().Equal(ts) {
		t.Fatal("fixed clock")
	}
}

func TestStep(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, Zone())
	s := NewStep(start, time.Second)
	a := s.Now()
	b := s.Now()
	if !b.After(a) {
		t.Fatal("step did not advance")
	}
}

func TestFormatParse(t *testing.T) {
	ts := time.Date(2026, 8, 19, 10, 0, 0, 0, Zone())
	s := Format(ts)
	if s != "2026-08-19 10:00:00" {
		t.Fatalf("format %s", s)
	}
	got, err := Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(ts) {
		t.Fatalf("parse %v != %v", got, ts)
	}
	if s2, _ := Parse(""); s2 != (time.Time{}) {
		t.Fatal("empty parse")
	}
}

func TestSince(t *testing.T) {
	if Since(time.Now(), time.Time{}) != 0 {
		t.Fatal("since zero")
	}
	d := Since(time.Now(), time.Now().Add(-time.Hour))
	if d < time.Hour-time.Minute {
		t.Fatalf("since %v", d)
	}
}

func TestDayBucket(t *testing.T) {
	ts := time.Date(2026, 8, 19, 10, 0, 0, 0, Zone())
	if DayBucket(ts) != "2026-08-19" {
		t.Fatalf("bucket %s", DayBucket(ts))
	}
	if !SameDay(ts, ts.Add(time.Hour)) {
		t.Fatal("same day")
	}
	if SameDay(ts, ts.Add(24*time.Hour)) {
		t.Fatalf("expected different day after 24h")
	}
}

func TestMinMax(t *testing.T) {
	a := time.Date(2026, 1, 1, 0, 0, 0, 0, Zone())
	b := time.Date(2026, 1, 2, 0, 0, 0, 0, Zone())
	if !Min(a, b).Equal(a) {
		t.Fatal("min")
	}
	if !Max(a, b).Equal(b) {
		t.Fatal("max")
	}
}
