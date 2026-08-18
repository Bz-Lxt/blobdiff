package engine

import (
	"bytes"
	"context"
	"testing"

	"github.com/Bz-Lxt/blobdiff/config"
	"github.com/Bz-Lxt/blobdiff/types"
)

func TestDeleteAbsentIsNoop(t *testing.T) {
	e := openT(t)
	blob, err := e.Delete(context.Background(), "missing")
	if err != nil {
		t.Fatalf("delete absent: %v", err)
	}
	if blob.Name != "" {
		t.Fatalf("delete absent should return zero blob, got %+v", blob)
	}
}

func TestDeleteReclaimsSharedBlock(t *testing.T) {
	e := openT(t)
	base := bytes.Repeat([]byte("A"), 4000)
	mustIngest(t, e, "a", base)
	before := e.TreeCount()
	// a second blob with identical content reuses every block, so the tree does
	// not grow and both manifests reference the same catalog rows.
	mustIngest(t, e, "b", base)
	if got := e.TreeCount(); got != before {
		t.Fatalf("identical ingest grew the tree: %d -> %d", before, got)
	}
	if _, err := e.Delete(context.Background(), "a"); err != nil {
		t.Fatalf("delete a: %v", err)
	}
	// deleting one of two referencing blobs must not remove the shared blocks
	if got := e.TreeCount(); got != before {
		t.Fatalf("delete of shared blob shrank the tree: %d -> %d", before, got)
	}
	// the surviving blob must still verify intact
	ok, err := e.Verify(context.Background(), "b")
	if err != nil || !ok {
		t.Fatalf("survivor failed verify after delete: %v %v", ok, err)
	}
}

func TestDeleteRemovesExclusiveBlock(t *testing.T) {
	e := openT(t)
	mustIngest(t, e, "only", []byte("unique body unique body unique body"))
	if _, err := e.Get(context.Background(), "only"); err != nil {
		t.Fatalf("ingest not visible: %v", err)
	}
	blob, err := e.Delete(context.Background(), "only")
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if blob.Bytes == 0 {
		t.Fatalf("delete returned zero bytes for a real blob")
	}
	if _, err := e.Get(context.Background(), "only"); err != types.ErrNotFound {
		t.Fatalf("deleted blob still visible: %v", err)
	}
	if got := e.TreeCount(); got != 0 {
		t.Fatalf("exclusive blocks not reclaimed: %d files remain", got)
	}
}

func TestDeleteSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{Dir: dir, Addr: ":0", Port: 18107}
	e1, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	mustIngest(t, e1, "r", []byte("restart delete restart delete restart delete"))
	if _, err := e1.Delete(context.Background(), "r"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	_ = e1.Close()

	e2, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer e2.Close()
	if _, err := e2.Get(context.Background(), "r"); err != types.ErrNotFound {
		t.Fatalf("delete not durable across restart: %v", err)
	}
}

func TestDeleteCanceled(t *testing.T) {
	e := openT(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := e.Delete(ctx, "c"); err != types.ErrCanceled {
		t.Fatalf("want canceled got %v", err)
	}
}

func TestExistsAndNames(t *testing.T) {
	e := openT(t)
	mustIngest(t, e, "one", []byte("body one body one"))
	mustIngest(t, e, "two", []byte("body two body two"))
	ok, err := e.Exists(context.Background(), "one")
	if err != nil || !ok {
		t.Fatalf("Exists one = %v %v", ok, err)
	}
	ok, err = e.Exists(context.Background(), "nope")
	if err != nil || ok {
		t.Fatalf("Exists nope = %v %v", ok, err)
	}
	names, err := e.Names(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 {
		t.Fatalf("Names = %+v", names)
	}
}
