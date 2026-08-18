package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/blobdiff/clock"
	"github.com/Bz-Lxt/blobdiff/types"
)

func openDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "diff.sqlite"), clock.Beijing{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestPutGetBlob(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	b := types.Blob{Name: "x", Digest: "d", Chunks: 3, Bytes: 100, Status: types.StatusIngested, Created: "now", Updated: "now"}
	if err := db.PutBlob(ctx, b); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetBlob(ctx, "x")
	if err != nil {
		t.Fatal(err)
	}
	if got.Digest != "d" || got.Chunks != 3 {
		t.Fatalf("get %+v", got)
	}
	if _, err := db.GetBlob(ctx, "missing"); err != types.ErrNotFound {
		t.Fatalf("missing want not found got %v", err)
	}
}

func TestPutBlobUpsert(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	_ = db.PutBlob(ctx, types.Blob{Name: "x", Digest: "d1", Chunks: 1, Status: types.StatusIngested, Created: "a", Updated: "a"})
	_ = db.PutBlob(ctx, types.Blob{Name: "x", Digest: "d2", Chunks: 2, Status: types.StatusApplied, Created: "a", Updated: "b"})
	got, _ := db.GetBlob(ctx, "x")
	if got.Digest != "d2" || got.Chunks != 2 {
		t.Fatalf("upsert %+v", got)
	}
}

func TestListAndDelete(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	_ = db.PutBlob(ctx, types.Blob{Name: "a", Digest: "1", Status: types.StatusIngested, Created: "1", Updated: "1"})
	_ = db.PutBlob(ctx, types.Blob{Name: "b", Digest: "2", Status: types.StatusIngested, Created: "2", Updated: "2"})
	list, _ := db.ListBlobs(ctx)
	if len(list) != 2 {
		t.Fatalf("list %d", len(list))
	}
	if err := db.DeleteBlob(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	list, _ = db.ListBlobs(ctx)
	if len(list) != 1 {
		t.Fatalf("after delete %d", len(list))
	}
}

func TestChunkDedupRefs(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	c := types.Chunk{Strong: "abc", Weak: 7, Size: 10}
	_ = db.PutChunk(ctx, c, "now")
	_ = db.PutChunk(ctx, c, "now") // second ingest of same chunk bumps refs
	got, err := db.GetChunk(ctx, "abc")
	if err != nil {
		t.Fatal(err)
	}
	_ = got
	has, _ := db.HasChunk(ctx, "abc")
	if !has {
		t.Fatal("has chunk")
	}
	n, _ := db.CountChunks(ctx)
	if n != 1 {
		t.Fatalf("want 1 distinct chunk got %d", n)
	}
}

func TestRefsReplace(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	refs := []types.Chunk{{Ord: 0, Strong: "a", Size: 1}, {Ord: 1, Strong: "b", Size: 2}}
	if err := db.PutRefs(ctx, "x", refs); err != nil {
		t.Fatal(err)
	}
	// re-put with different content clears stale ordinals
	refs2 := []types.Chunk{{Ord: 0, Strong: "c", Size: 3}}
	if err := db.PutRefs(ctx, "x", refs2); err != nil {
		t.Fatal(err)
	}
	got, _ := db.Refs(ctx, "x")
	if len(got) != 1 || got[0].Strong != "c" {
		t.Fatalf("refs %+v", got)
	}
}

func TestMeta(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	if err := db.SetMeta(ctx, "k", "v"); err != nil {
		t.Fatal(err)
	}
	got, _ := db.Meta(ctx, "k")
	if got != "v" {
		t.Fatalf("meta %s", got)
	}
	all, _ := db.AllMeta(ctx)
	if all["k"] != "v" {
		t.Fatal("allmeta")
	}
	has, _ := db.MetaHas(ctx, "k")
	if !has {
		t.Fatal("metahas")
	}
	removed, _ := db.DeleteMeta(ctx, "k")
	if !removed {
		t.Fatal("delete meta")
	}
}

func TestTotalBytes(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	_ = db.PutBlob(ctx, types.Blob{Name: "a", Digest: "1", Bytes: 100, Status: types.StatusIngested, Created: "1", Updated: "1"})
	_ = db.PutBlob(ctx, types.Blob{Name: "b", Digest: "2", Bytes: 200, Status: types.StatusIngested, Created: "2", Updated: "2"})
	n, _ := db.TotalBytes(ctx)
	if n != 300 {
		t.Fatalf("total %d", n)
	}
	c, _ := db.CountBlobs(ctx)
	if c != 2 {
		t.Fatalf("count %d", c)
	}
}
