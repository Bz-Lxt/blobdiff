package engine

import (
	"context"

	"github.com/Bz-Lxt/blobdiff/clock"
	"github.com/Bz-Lxt/blobdiff/config"
	"github.com/Bz-Lxt/blobdiff/digest"
	"github.com/Bz-Lxt/blobdiff/textutil"
	"github.com/Bz-Lxt/blobdiff/types"
)

// Verify reassembles the body of name from its chunk references and checks that
// the concatenated bytes hash back to the stored digest. It returns true when
// the blob is intact and false (without error) when a block is missing or
// corrupt, so callers can distinguish "verified" from "not verified".
func (e *Engine) Verify(ctx context.Context, name string) (bool, error) {
	name = textutil.NormalizeName(name)
	if !config.ValidName(name) {
		return false, types.ErrInvalid
	}
	blob, err := e.db.GetBlob(ctx, name)
	if err != nil {
		return false, err
	}
	refs, err := e.db.Refs(ctx, name)
	if err != nil {
		return false, err
	}
	rd := digest.NewReader()
	for _, c := range refs {
		block, err := e.readChunk(c.Strong)
		if err != nil {
			e.publishErr("verify", name, "missing block "+c.Strong, err)
			_ = e.db.TouchStatus(ctx, name, types.StatusStale, clock.Format(e.clock.Now()))
			return false, nil
		}
		_, _ = rd.Write(block)
	}
	ok := rd.Sum() == blob.Digest
	status := types.StatusVerified
	if !ok {
		status = types.StatusStale
	}
	_ = e.db.TouchStatus(ctx, name, status, clock.Format(e.clock.Now()))
	e.metric.Add("verifies", 1)
	if ok {
		e.metric.Add("verify_ok", 1)
	} else {
		e.metric.Add("verify_fail", 1)
	}
	return ok, nil
}
