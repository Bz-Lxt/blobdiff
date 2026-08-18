package event

import (
	"strings"
	"testing"
)

func TestMarshalRoundTrip(t *testing.T) {
	ev := Event{Kind: "ingest", ID: "blob-a", Note: "ok", Stamp: "2026-08-19T10:00:00+08:00"}
	raw, err := MarshalEvent(ev)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	back, err := UnmarshalEvent(raw)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if back != ev {
		t.Fatalf("round trip mismatch: %+v vs %+v", back, ev)
	}
	empty, err := UnmarshalEvent([]byte("   "))
	if err != nil || empty != (Event{}) {
		t.Fatalf("empty unmarshal = %+v %v", empty, err)
	}
}

func TestMarshalAllRoundTrip(t *testing.T) {
	evs := []Event{
		{Kind: "ingest", ID: "a"},
		{Kind: "apply", ID: "b", Err: "not_found"},
	}
	raw, err := MarshalAll(evs)
	if err != nil {
		t.Fatalf("MarshalAll: %v", err)
	}
	back, err := UnmarshalAll(raw)
	if err != nil || len(back) != 2 {
		t.Fatalf("UnmarshalAll: %v %d", err, len(back))
	}
	if back[1].Err != "not_found" {
		t.Fatalf("back[1].Err = %q", back[1].Err)
	}
	if out, _ := UnmarshalAll(nil); out != nil {
		t.Fatalf("nil UnmarshalAll = %+v", out)
	}
}

func TestPredicates(t *testing.T) {
	evs := []Event{
		{Kind: "ingest", ID: "a", Stamp: "2026-08-19T10:00:00+08:00"},
		{Kind: "apply", ID: "a", Err: "x", Stamp: "2026-08-19T11:00:00+08:00"},
		{Kind: "verify", ID: "b", Note: "fresh bytes", Stamp: "2026-08-19T12:00:00+08:00"},
	}
	if len(Query(evs, WithKind("ingest"))) != 1 {
		t.Fatalf("WithKind")
	}
	if len(Query(evs, WithID("a"))) != 2 {
		t.Fatalf("WithID")
	}
	if len(Query(evs, WithErr())) != 1 {
		t.Fatalf("WithErr")
	}
	if got := Query(evs, WithNote("fresh")); len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("WithNote = %+v", got)
	}
	if got := Query(evs, StampRange("2026-08-19T11:00:00+08:00", "2026-08-19T12:00:00+08:00")); len(got) != 2 {
		t.Fatalf("StampRange = %+v", got)
	}
	if got := Query(evs, And(WithKind("apply"), WithErr())); len(got) != 1 {
		t.Fatalf("And = %+v", got)
	}
	if got := Query(evs, Or(WithKind("ingest"), WithKind("verify"))); len(got) != 2 {
		t.Fatalf("Or = %+v", got)
	}
	if got := Query(evs, Not(WithErr())); len(got) != 2 {
		t.Fatalf("Not = %+v", got)
	}
	if first, ok := First(evs, WithKind("verify")); !ok || first.ID != "b" {
		t.Fatalf("First = %+v %v", first, ok)
	}
	if _, ok := First(evs, WithKind("nope")); ok {
		t.Fatalf("First missing should be false")
	}
	// nil predicate returns all
	if len(Query(evs, nil)) != 3 {
		t.Fatalf("nil predicate should return all")
	}
}

func TestFormatAndSummary(t *testing.T) {
	ev := Event{Stamp: "T", Kind: "ingest", ID: "a", Note: "ok", Err: "boom"}
	line := Format(ev)
	if !strings.Contains(line, "T") || !strings.Contains(line, "[a]") || !strings.Contains(line, "err=boom") {
		t.Fatalf("Format = %q", line)
	}
	if Format(Event{}) != "" {
		t.Fatalf("Format empty should be empty")
	}
	evs := []Event{{Kind: "x"}, {Kind: "y", Err: "e"}}
	lines := FormatLines(evs)
	if !strings.Contains(lines, "err=e") {
		t.Fatalf("FormatLines = %q", lines)
	}
	summary := SummaryLine(evs)
	if !strings.Contains(summary, "2") || !strings.Contains(summary, "1") || !strings.Contains(summary, "error") {
		t.Fatalf("SummaryLine = %q", summary)
	}
	if SummaryLine(nil) != "no activity" {
		t.Fatalf("empty SummaryLine = %q", SummaryLine(nil))
	}
	all := []Event{{Kind: "ingest"}}
	if got := SummaryLine(all); !strings.Contains(got, "all ok") {
		t.Fatalf("ok SummaryLine = %q", got)
	}
}

func TestDistinctKindsAndErrorRate(t *testing.T) {
	evs := []Event{
		{Kind: "ingest"},
		{Kind: "ingest"},
		{Kind: "apply", Err: "x"},
	}
	kinds := DistinctKinds(evs)
	if len(kinds) != 2 {
		t.Fatalf("DistinctKinds = %+v", kinds)
	}
	if got := ErrorRate(evs); got < 0.32 || got > 0.34 {
		t.Fatalf("ErrorRate = %v, want ~0.333", got)
	}
	if ErrorRate(nil) != 0 {
		t.Fatalf("empty ErrorRate")
	}
}

func TestFilterHelpers(t *testing.T) {
	evs := []Event{
		{Kind: "ingest", ID: "a"},
		{Kind: "apply", ID: "b", Err: "e"},
		{Kind: "ingest", ID: "c"},
	}
	if len(FilterKind(evs, "ingest")) != 2 {
		t.Fatalf("FilterKind")
	}
	if len(FilterErr(evs)) != 1 {
		t.Fatalf("FilterErr")
	}
	if len(FilterID(evs, "a")) != 1 {
		t.Fatalf("FilterID")
	}
	last, ok := Last(evs, "ingest")
	if !ok || last.ID != "c" {
		t.Fatalf("Last = %+v %v", last, ok)
	}
	if CountKind(evs, "ingest") != 2 {
		t.Fatalf("CountKind")
	}
	if len(GroupByKind(evs)["ingest"]) != 2 {
		t.Fatalf("GroupByKind")
	}
	r := Recent(evs, 2)
	if len(r) != 2 || r[1].ID != "c" {
		t.Fatalf("Recent = %+v", r)
	}
	if len(Recent(evs, 0)) != 3 {
		t.Fatalf("Recent(0) should return all")
	}
	if KindOf(evs[0]) != "ingest" || IsErr(evs[1]) != true || StampOf(evs[0]) != evs[0].Stamp {
		t.Fatalf("accessors wrong")
	}
}
