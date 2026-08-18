package engine

import (
	"context"
	"encoding/json"
	"path/filepath"

	"github.com/Bz-Lxt/blobdiff/chunk"
	"github.com/Bz-Lxt/blobdiff/clock"
	"github.com/Bz-Lxt/blobdiff/config"
	"github.com/Bz-Lxt/blobdiff/digest"
	"github.com/Bz-Lxt/blobdiff/event"
	"github.com/Bz-Lxt/blobdiff/segment"
	"github.com/Bz-Lxt/blobdiff/textutil"
	"github.com/Bz-Lxt/blobdiff/types"
	"github.com/Bz-Lxt/blobdiff/wal"
)

// ingestEvent is the journaled payload of an Ingest. Replay re-applies the
// manifest and chunk references so a crash between the journal append and the
// database commit does not lose the blob.
type ingestEvent struct {
	Blob   types.Blob    `json:"blob"`
	Chunks []types.Chunk `json:"chunks"`
	Digest string        `json:"digest"`
}

// Ingest chunks body, deduplicates the blocks against the content-addressed
// tree and commits a new manifest under name. The write path checks the
// context before it touches the journal so an already-canceled context returns
// immediately without leaving a half-committed record. Once the journal entry
// is durable the commit runs to completion: a crash afterwards is recovered
// by replay on the next Open.
func (e *Engine) Ingest(ctx context.Context, name string, body []byte) (types.Blob, error) {
	if err := ctx.Err(); err != nil {
		return types.Blob{}, types.ErrCanceled
	}
	name = textutil.NormalizeName(name)
	if !config.ValidName(name) {
		return types.Blob{}, types.ErrInvalid
	}
	if !e.quota.Acquire() {
		return types.Blob{}, types.ErrQuota
	}
	defer e.quota.Release()

	blocks := chunk.Split(body, e.cfg.ChunkSize)
	chunks := make([]types.Chunk, 0, len(blocks))
	now := clock.Format(e.clock.Now())
	written := 0
	for i, block := range blocks {
		strong := digest.Sum(block)
		weak := digest.Weak(block)
		c := types.Chunk{Ord: i, Strong: strong, Weak: weak, Size: len(block)}
		if e.ensureChunk(ctx, c, block, now) {
			written++
		}
		chunks = append(chunks, c)
	}
	bodyDigest := digest.Sum(body)
	blob := types.Blob{
		Name: name, Digest: bodyDigest, Chunks: len(chunks),
		Bytes: int64(len(body)), Status: types.StatusIngested,
		Created: now, Updated: now,
	}
	payload, _ := json.Marshal(ingestEvent{Blob: blob, Chunks: chunks, Digest: bodyDigest})
	if err := e.wal.Append(wal.Record{Op: "ingest", Body: payload, Stamp: now}); err != nil {
		e.publishErr("ingest", name, "wal append", err)
		return types.Blob{}, err
	}
	if err := e.commitIngest(ctx, blob, chunks); err != nil {
		e.publishErr("ingest", name, "commit", err)
		return types.Blob{}, err
	}
	e.metric.Add("ingested", 1)
	e.metric.Add("chunks_written", int64(written))
	e.metric.Add("bytes_ingested", int64(len(body)))
	e.events.Publish(event.Event{Kind: "ingest", ID: name, Note: segment.HumanSize(int64(len(body))), Stamp: now})
	return blob, nil
}

// commitIngest is the database commit point, kept separate so replay can call
// it without re-running the chunking.
func (e *Engine) commitIngest(ctx context.Context, blob types.Blob, chunks []types.Chunk) error {
	if err := e.db.PutBlob(ctx, blob); err != nil {
		return err
	}
	return e.db.PutRefs(ctx, blob.Name, chunks)
}

// ensureChunk makes a block durable. It returns true when the block was newly
// written to the chunk tree and false when it already existed, which lets the
// caller count dedup savings. The bloom filter is the fast negative path; a
// positive answer still confirms against the catalog before skipping the write.
func (e *Engine) ensureChunk(ctx context.Context, c types.Chunk, block []byte, created string) bool {
	if !e.bloom.MayHave(c.Strong) {
		// almost certainly new: write then record
		e.writeChunk(c.Strong, block)
		_ = e.db.PutChunk(ctx, c, created)
		e.bloom.Add(c.Strong)
		return true
	}
	if has, _ := e.db.HasChunk(ctx, c.Strong); has {
		// already catalogued by a concurrent ingest; bump the refcount
		_ = e.db.PutChunk(ctx, c, created)
		return false
	}
	// bloom collision: the block really is new
	e.writeChunk(c.Strong, block)
	_ = e.db.PutChunk(ctx, c, created)
	e.bloom.Add(c.Strong)
	return true
}

// writeChunk stores a block under its content address in the chunk tree, using
// the two-level shard layout from segment.Name so no single directory grows
// without bound.
func (e *Engine) writeChunk(strong string, block []byte) {
	shard := filepath.Join(e.ChunkDir(), segment.ShardDir(strong))
	_ = segment.Write(shard, strong, block)
}

// readChunk loads a block by content address, returning ErrIntegrity when the
// bytes on disk do not hash back to the address that named them.
func (e *Engine) readChunk(strong string) ([]byte, error) {
	shard := filepath.Join(e.ChunkDir(), segment.ShardDir(strong))
	body, err := segment.Read(shard, strong)
	if err != nil {
		return nil, types.ErrIntegrity
	}
	if digest.Sum(body) != strong {
		return nil, types.ErrIntegrity
	}
	return body, nil
}

// chunkExists is a positive existence check used by Apply to decide whether a
// copy target is already present.
func (e *Engine) chunkExists(ctx context.Context, strong string) bool {
	if !e.bloom.MayHave(strong) {
		return false
	}
	has, _ := e.db.HasChunk(ctx, strong)
	return has
}
