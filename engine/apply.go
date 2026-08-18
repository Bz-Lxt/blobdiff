package engine

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/blobdiff/clock"
	"github.com/Bz-Lxt/blobdiff/config"
	"github.com/Bz-Lxt/blobdiff/digest"
	"github.com/Bz-Lxt/blobdiff/event"
	"github.com/Bz-Lxt/blobdiff/segment"
	"github.com/Bz-Lxt/blobdiff/textutil"
	"github.com/Bz-Lxt/blobdiff/types"
	"github.com/Bz-Lxt/blobdiff/wal"
)

// applyEvent is the journaled payload of an Apply. Replaying it reconstructs
// the manifest and chunk references from the delta without needing the original
// bytes of the copy sources.
type applyEvent struct {
	Blob   types.Blob    `json:"blob"`
	Chunks []types.Chunk `json:"chunks"`
}

// Apply consumes a delta and commits the reconstructed body under name. Each
// copy instruction is satisfied from the content-addressed tree; each literal
// instruction is stored as a new chunk. The reconstructed body is verified
// against the delta digest before commit so a malformed delta cannot corrupt
// the store.
func (e *Engine) Apply(ctx context.Context, name string, delta types.Delta) (types.Blob, error) {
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

	now := clock.Format(e.clock.Now())
	chunks := make([]types.Chunk, 0, len(delta.Ops))
	var body []byte
	for _, op := range delta.Ops {
		switch op.Kind {
		case types.OpCopy:
			block, err := e.readChunk(op.Strong)
			if err != nil {
				e.publishErr("apply", name, "missing copy target "+op.Strong, err)
				return types.Blob{}, err
			}
			body = append(body, block...)
			chunks = append(chunks, types.Chunk{Ord: len(chunks), Strong: op.Strong, Weak: op.Weak, Size: len(block)})
		case types.OpLiteral:
			strong := digest.Sum(op.Data)
			weak := digest.Weak(op.Data)
			if !e.chunkExists(ctx, strong) {
				e.writeChunk(strong, op.Data)
				_ = e.db.PutChunk(ctx, types.Chunk{Strong: strong, Weak: weak, Size: len(op.Data)}, now)
				e.bloom.Add(strong)
			} else {
				_ = e.db.PutChunk(ctx, types.Chunk{Strong: strong, Weak: weak, Size: len(op.Data)}, now)
			}
			body = append(body, op.Data...)
			chunks = append(chunks, types.Chunk{Ord: len(chunks), Strong: strong, Weak: weak, Size: len(op.Data)})
		default:
			return types.Blob{}, types.ErrInvalid
		}
	}
	if got := digest.Sum(body); got != delta.Digest {
		e.publishErr("apply", name, "digest mismatch", types.ErrIntegrity)
		return types.Blob{}, types.ErrIntegrity
	}
	blob := types.Blob{
		Name: name, Digest: delta.Digest, Chunks: len(chunks),
		Bytes: int64(len(body)), Status: types.StatusApplied,
		Created: now, Updated: now,
	}
	payload, _ := json.Marshal(applyEvent{Blob: blob, Chunks: chunks})
	if err := e.wal.Append(wal.Record{Op: "apply", Body: payload, Stamp: now}); err != nil {
		e.publishErr("apply", name, "wal append", err)
		return types.Blob{}, err
	}
	if err := e.db.PutBlob(ctx, blob); err != nil {
		e.publishErr("apply", name, "commit", err)
		return types.Blob{}, err
	}
	if err := e.db.PutRefs(ctx, name, chunks); err != nil {
		e.publishErr("apply", name, "refs", err)
		return types.Blob{}, err
	}
	e.metric.Add("applied", 1)
	e.metric.Add("bytes_applied", int64(len(body)))
	e.events.Publish(event.Event{Kind: "apply", ID: name, Note: segment.HumanSize(int64(len(body))), Stamp: now})
	return blob, nil
}

// UnmarshalDelta decodes a JSON delta payload, used by the HTTP handler so the
// transport layer does not need to import the types package directly.
func UnmarshalDelta(raw []byte) (types.Delta, error) {
	var d types.Delta
	if err := json.Unmarshal(raw, &d); err != nil {
		return d, err
	}
	return d, nil
}
