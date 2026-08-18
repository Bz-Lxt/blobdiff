package engine

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/blobdiff/chunk"
	"github.com/Bz-Lxt/blobdiff/clock"
	"github.com/Bz-Lxt/blobdiff/digest"
	"github.com/Bz-Lxt/blobdiff/event"
	"github.com/Bz-Lxt/blobdiff/segment"
	"github.com/Bz-Lxt/blobdiff/types"
)

// DeltaHandler is the signature the HTTP layer uses to register the delta
// endpoint, kept exported so the handler package does not import engine
// internals to satisfy the mux.
type DeltaHandler func(ctx context.Context, from string, body []byte) (types.Delta, error)

// delta computes a minimal update that turns the body described by oldSig into
// newBody. Every block of newBody that already appears in oldSig becomes a copy
// instruction that references the existing content address; blocks that do not
// appear become literal instructions carrying their bytes. The delta therefore
// only transmits the blocks the receiver is missing, which is the rsync
// invariant the service is built around.
func (e *Engine) Delta(ctx context.Context, oldSig types.Signature, newBody []byte) (types.Delta, error) {
	if err := ctx.Err(); err != nil {
		return types.Delta{}, types.ErrCanceled
	}
	lookup := oldSig.IndexByStrong()
	blocks := chunk.Split(newBody, e.cfg.ChunkSize)
	ops := make([]types.DeltaOp, 0, len(blocks))
	now := clock.Format(e.clock.Now())
	for _, block := range blocks {
		strong := digest.Sum(block)
		if _, ok := lookup[strong]; ok {
			ops = append(ops, types.DeltaOp{Kind: types.OpCopy, Strong: strong, Weak: digest.Weak(block), Size: len(block)})
			continue
		}
		// fall back to a weak-only match: two different bytes can share a weak
		// fingerprint only by collision, so a strong comparison settles it.
		if hit, ok := weakHit(oldSig, digest.Weak(block)); ok && chunk.StrongMatches(block, hit.Strong) {
			ops = append(ops, types.DeltaOp{Kind: types.OpCopy, Strong: hit.Strong, Weak: hit.Weak, Size: len(block)})
			continue
		}
		data := make([]byte, len(block))
		copy(data, block)
		ops = append(ops, types.DeltaOp{Kind: types.OpLiteral, Data: data, Size: len(data)})
	}
	d := types.Delta{Name: oldSig.Name, Digest: digest.Sum(newBody), Bytes: int64(len(newBody)), Ops: ops}
	e.metric.Add("deltas", 1)
	e.metric.Add("delta_copies", int64(d.Copies()))
	e.metric.Add("delta_literals", int64(d.Literals()))
	e.events.Publish(event.Event{Kind: "delta", ID: oldSig.Name, Note: segment.HumanSize(int64(len(newBody))), Stamp: now})
	return d, nil
}

// weakHit returns the first chunk in sig whose weak fingerprint matches want.
// It backs the rare case where a strong address was not precomputed but a
// weak candidate is available.
func weakHit(sig types.Signature, want uint32) (types.Chunk, bool) {
	for _, c := range sig.Chunks {
		if c.Weak == want {
			return c, true
		}
	}
	return types.Chunk{}, false
}

// DeltaApply is the convenience that fuses Delta and Apply: given an existing
// blob, it computes the delta to newBody and immediately applies it under
// name. It is the single-call "update a blob" entry point.
func (e *Engine) DeltaApply(ctx context.Context, from, name string, newBody []byte) (types.Blob, error) {
	if err := ctx.Err(); err != nil {
		return types.Blob{}, types.ErrCanceled
	}
	sig, err := e.Signature(ctx, from)
	if err != nil {
		return types.Blob{}, err
	}
	d, err := e.Delta(ctx, sig, newBody)
	if err != nil {
		return types.Blob{}, err
	}
	return e.Apply(ctx, name, d)
}

// MarshalDelta encodes a delta for transport or journaling.
func MarshalDelta(d types.Delta) ([]byte, error) {
	return json.Marshal(d)
}

// MarshalSignature encodes a signature for transport.
func MarshalSignature(s types.Signature) ([]byte, error) {
	return json.Marshal(s)
}
