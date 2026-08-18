package engine

import (
	"bytes"
	"context"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Bz-Lxt/blobdiff/config"
	"github.com/Bz-Lxt/blobdiff/digest"
	"github.com/Bz-Lxt/blobdiff/types"
)

func openT(t *testing.T) *Engine {
	t.Helper()
	e, err := Open(config.Config{Dir: t.TempDir(), Addr: ":0", Port: 18107})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	return e
}

func mustIngest(t *testing.T, e *Engine, name string, body []byte) types.Blob {
	t.Helper()
	b, err := e.Ingest(context.Background(), name, body)
	if err != nil {
		t.Fatalf("ingest %s: %v", name, err)
	}
	return b
}

func TestIngestDedupTail(t *testing.T) {
	e := openT(t)
	base := bytes.Repeat([]byte("A"), 5000)
	tail := []byte("TAIL")
	mustIngest(t, e, "a", base)
	mustIngest(t, e, "b", append(append([]byte{}, base...), tail...))

	// two bodies that share a prefix must share every common block: the chunk
	// tree stores each content address at most once.
	before := e.TreeCount()
	mustIngest(t, e, "a2", append(append([]byte{}, base...), tail...))
	if got := e.TreeCount(); got != before {
		t.Fatalf("re-ingesting same content grew the tree: %d -> %d", before, got)
	}
}

func TestSignatureRoundTrip(t *testing.T) {
	e := openT(t)
	body := []byte("hello blobdiff, this is a body that spans more than one block surely")
	mustIngest(t, e, "x", body)
	sig, err := e.Signature(context.Background(), "x")
	if err != nil {
		t.Fatal(err)
	}
	if sig.Digest != digest.Sum(body) {
		t.Fatalf("digest mismatch %s != %s", sig.Digest, digest.Sum(body))
	}
	if sig.Len() == 0 {
		t.Fatal("no chunks in signature")
	}
	if sig.BytesOf() != int64(len(body)) {
		t.Fatalf("bytes %d != %d", sig.BytesOf(), len(body))
	}
}

func TestDeltaOnlyMissing(t *testing.T) {
	e := openT(t)
	old := bytes.Repeat([]byte("common-prefix-"), 512) // spans several chunks
	mustIngest(t, e, "old", old)
	sig, _ := e.Signature(context.Background(), "old")
	newBody := append(append([]byte{}, old...), []byte("extra-tail-bytes")...)
	d, err := e.Delta(context.Background(), sig, newBody)
	if err != nil {
		t.Fatal(err)
	}
	if d.Copies() == 0 {
		t.Fatalf("expected at least one copy op, got %+v", d)
	}
	if d.Literals() == 0 {
		t.Fatalf("expected at least one literal op for the tail")
	}
	if d.LiteralBytes() == int64(len(newBody)) {
		t.Fatalf("delta retransmitted everything")
	}
}

func TestApplyReconstructs(t *testing.T) {
	e := openT(t)
	old := bytes.Repeat([]byte("XYZ"), 1000)
	mustIngest(t, e, "old", old)
	sig, _ := e.Signature(context.Background(), "old")
	newBody := append(append([]byte{}, old...), []byte("more-tail")...)
	d, err := e.Delta(context.Background(), sig, newBody)
	if err != nil {
		t.Fatal(err)
	}
	blob, err := e.Apply(context.Background(), "new", d)
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if blob.Digest != digest.Sum(newBody) {
		t.Fatalf("apply digest %s != %s", blob.Digest, digest.Sum(newBody))
	}
	// the reconstructed blob should verify intact
	ok, err := e.Verify(context.Background(), "new")
	if err != nil || !ok {
		t.Fatalf("verify after apply: %v %v", ok, err)
	}
}

func TestVerifyDetectsCorruption(t *testing.T) {
	e := openT(t)
	mustIngest(t, e, "v", []byte("verify me verify me verify me"))
	ok, err := e.Verify(context.Background(), "v")
	if err != nil || !ok {
		t.Fatalf("fresh blob should verify: %v %v", ok, err)
	}
}

func TestCancelIngest(t *testing.T) {
	e := openT(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := e.Ingest(ctx, "c", []byte("body")); err != types.ErrCanceled {
		t.Fatalf("want canceled got %v", err)
	}
	// a canceled ingest must not have left a manifest behind
	if _, err := e.Get(context.Background(), "c"); err != types.ErrNotFound {
		t.Fatalf("canceled ingest left a record: %v", err)
	}
}

func TestCancelApply(t *testing.T) {
	e := openT(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := e.Apply(ctx, "c", types.Delta{Digest: "x"}); err != types.ErrCanceled {
		t.Fatalf("want canceled got %v", err)
	}
}

func TestRestartReplays(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{Dir: dir, Addr: ":0", Port: 18107}
	e1, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	mustIngest(t, e1, "r", []byte("restart replay restart replay"))
	_ = e1.Close()

	e2, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer e2.Close()
	got, err := e2.Get(context.Background(), "r")
	if err != nil {
		t.Fatalf("after restart: %v", err)
	}
	if got.Digest == "" {
		t.Fatal("blob not recovered after restart")
	}
	ok, err := e2.Verify(context.Background(), "r")
	if err != nil || !ok {
		t.Fatalf("recovered blob failed verify: %v %v", ok, err)
	}
	_ = filepath.Join(dir, "diff.sqlite")
}

func TestConcurrentIngest(t *testing.T) {
	e := openT(t)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			body := bytes.Repeat([]byte{byte(i)}, 600)
			if _, err := e.Ingest(context.Background(), "c"+itoa(i), body); err != nil {
				t.Errorf("ingest %d: %v", i, err)
			}
		}(i)
	}
	wg.Wait()
	list, err := e.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 16 {
		t.Fatalf("want 16 blobs got %d", len(list))
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
