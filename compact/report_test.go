package compact

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/blobdiff/store"
)

func openTestDB(t *testing.T) *store.DB {
	t.Helper()
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "t.sqlite"), nil)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestScanRowsReadsCatalog(t *testing.T) {
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "t.sqlite"), nil)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	ctx := context.Background()
	for _, r := range []struct {
		id   string
		size int
		refs int
	}{
		{"aa", 100, 0},
		{"bb", 200, 3},
		{"cc", 50, 0},
		{"dd", 400, 1},
	} {
		if _, err := db.SQL().ExecContext(ctx,
			`INSERT INTO chunks(id,size,weak,strong,refs,created) VALUES(?,?,?,?,?,?)`,
			r.id, r.size, uint32(0), r.id, r.refs, "now"); err != nil {
			t.Fatalf("insert %s: %v", r.id, err)
		}
	}
	rows, err := ScanRows(ctx, db)
	if err != nil {
		t.Fatalf("ScanRows: %v", err)
	}
	if len(rows) != 4 {
		t.Fatalf("got %d rows, want 4", len(rows))
	}
	rep := BuildReport(rows)
	if rep.Total != 4 {
		t.Fatalf("Total = %d", rep.Total)
	}
	if rep.Orphan != 2 {
		t.Fatalf("Orphan = %d, want 2", rep.Orphan)
	}
	if rep.Live != 2 {
		t.Fatalf("Live = %d, want 2", rep.Live)
	}
	if rep.TotalBytes != 750 {
		t.Fatalf("TotalBytes = %d, want 750", rep.TotalBytes)
	}
	if rep.OrphanBytes != 150 {
		t.Fatalf("OrphanBytes = %d, want 150", rep.OrphanBytes)
	}
	if got := rep.FragmentationScore(); got < 0.19 || got > 0.21 {
		t.Fatalf("score = %v, want ~0.2", got)
	}
	if got := rep.LiveRatio(); got != 0.5 {
		t.Fatalf("LiveRatio = %v, want 0.5", got)
	}
	if got := rep.MeanRefs(); got != 2 {
		t.Fatalf("MeanRefs = %v, want 2", got)
	}
	if len(rep.HotRows) == 0 || rep.HotRows[0].Refs != 3 {
		t.Fatalf("HotRows[0] = %+v, want refs 3", rep.HotRows[0])
	}
	if len(rep.ColdRows) == 0 || rep.ColdRows[0].Refs != 0 {
		t.Fatalf("ColdRows[0] = %+v, want refs 0", rep.ColdRows[0])
	}
	keys, _ := rep.RefBuckets()
	if len(keys) != 3 { // refs 0,1,3
		t.Fatalf("buckets = %v", keys)
	}
	if len(rep.HotIDs()) == 0 || rep.HotIDs()[0] != "bb" {
		t.Fatalf("HotIDs = %v", rep.HotIDs())
	}
}

func TestBuildReportEmpty(t *testing.T) {
	rep := BuildReport(nil)
	if rep.Total != 0 || rep.FragmentationScore() != 0 || rep.LiveRatio() != 0 {
		t.Fatalf("empty report not zeroed: %+v", rep)
	}
	if rep.RecommendReclaim() {
		t.Fatalf("empty report should not recommend reclaim")
	}
}

func TestRecommendReclaimThreshold(t *testing.T) {
	rows := []Row{
		{ID: "a", Size: 1000, Refs: 1, Strong: "a"},
		{ID: "b", Size: 100, Refs: 0, Strong: "b"},
	}
	rep := BuildReport(rows)
	// orphan bytes 100 / total 1100 ~ 0.09 -> should recommend
	if !rep.RecommendReclaim() {
		t.Fatalf("score ~0.09 should recommend reclaim")
	}
	// tiny orphan under threshold
	rows2 := []Row{
		{ID: "a", Size: 100000, Refs: 1, Strong: "a"},
		{ID: "b", Size: 1, Refs: 0, Strong: "b"},
	}
	rep2 := BuildReport(rows2)
	if rep2.RecommendReclaim() {
		t.Fatalf("score ~0.00001 should not recommend reclaim")
	}
}

func TestReportMerge(t *testing.T) {
	a := BuildReport([]Row{{ID: "a", Size: 10, Refs: 1, Strong: "a"}, {ID: "b", Size: 20, Refs: 0, Strong: "b"}})
	b := BuildReport([]Row{{ID: "c", Size: 30, Refs: 2, Strong: "c"}, {ID: "d", Size: 40, Refs: 0, Strong: "d"}})
	a.Merge(b)
	if a.Total != 4 || a.Orphan != 2 || a.Live != 2 {
		t.Fatalf("merge totals wrong: %+v", a)
	}
	if a.TotalBytes != 100 || a.OrphanBytes != 60 {
		t.Fatalf("merge bytes wrong: %+v", a)
	}
}
