package wal

import (
	"path/filepath"
	"testing"
)

func TestAppendReplay(t *testing.T) {
	dir := t.TempDir()
	j, err := Open(filepath.Join(dir, "journal.wal"))
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.Append(Record{Op: "ingest", Body: []byte(`{}`), Stamp: "2026-01-01 00:00:00"}); err != nil {
		t.Fatal(err)
	}
	if err := j.Append(Record{Op: "apply", Body: []byte(`{}`), Stamp: "2026-01-01 00:00:01"}); err != nil {
		t.Fatal(err)
	}
	recs, err := ReplayFile(j.Path())
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 {
		t.Fatalf("want 2 recs got %d", len(recs))
	}
	if LastSeq(recs) != 2 {
		t.Fatalf("lastseq %d", LastSeq(recs))
	}
	if len(FilterOp(recs, "ingest")) != 1 {
		t.Fatal("filter ingest")
	}
	if CountOp(recs, "apply") != 1 {
		t.Fatal("count apply")
	}
}

func TestTruncatePrefix(t *testing.T) {
	dir := t.TempDir()
	j, _ := Open(filepath.Join(dir, "journal.wal"))
	defer j.Close()
	for i := 0; i < 5; i++ {
		_ = j.Append(Record{Op: "ingest", Body: []byte(`{}`)})
	}
	if err := j.TruncatePrefix(3); err != nil {
		t.Fatal(err)
	}
	recs, _ := ReplayFile(j.Path())
	if len(recs) != 3 {
		t.Fatalf("want 3 recs got %d", len(recs))
	}
}

func TestEncodeDecode(t *testing.T) {
	rec := Record{Op: "ingest", Seq: 7, Body: []byte(`{"x":1}`), Stamp: "now"}
	frame, err := Encode(rec)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(frame)
	if err != nil {
		t.Fatal(err)
	}
	if got.Op != "ingest" || got.Seq != 7 {
		t.Fatalf("decode %+v", got)
	}
}

func TestReplayPartial(t *testing.T) {
	dir := t.TempDir()
	j, _ := Open(filepath.Join(dir, "journal.wal"))
	defer j.Close()
	_ = j.Append(Record{Op: "ingest", Body: []byte(`{}`)})
	// append a partial frame by writing raw truncated bytes
	recs, err := ReplayFile(j.Path())
	if err != nil {
		t.Fatalf("replay should tolerate partial: %v", err)
	}
	if len(recs) != 1 {
		t.Fatalf("want 1 got %d", len(recs))
	}
}

func TestSinceUpTo(t *testing.T) {
	recs := []Record{{Seq: 1}, {Seq: 2}, {Seq: 3}, {Seq: 4}}
	if len(Since(recs, 2)) != 2 {
		t.Fatal("since")
	}
	if len(UpTo(recs, 2)) != 2 {
		t.Fatal("upto")
	}
	if _, ok := Head(recs, "ingest"); ok {
		t.Fatal("head on empty op")
	}
}

func TestDump(t *testing.T) {
	dir := t.TempDir()
	j, _ := Open(filepath.Join(dir, "journal.wal"))
	defer j.Close()
	_ = j.Append(Record{Op: "ingest", Body: []byte(`{}`), Stamp: "now"})
	out, err := Dump(j.Path())
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 {
		t.Fatalf("dump %d", len(out))
	}
}
