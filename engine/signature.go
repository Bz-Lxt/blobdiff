package engine

import (
	"context"

	"github.com/Bz-Lxt/blobdiff/config"
	"github.com/Bz-Lxt/blobdiff/textutil"
	"github.com/Bz-Lxt/blobdiff/types"
)

// Signature exports the block table of a blob. It is the input a caller passes
// to Delta to compute a minimal update without re-reading the original bytes.
func (e *Engine) Signature(ctx context.Context, name string) (types.Signature, error) {
	name = textutil.NormalizeName(name)
	if !config.ValidName(name) {
		return types.Signature{}, types.ErrInvalid
	}
	blob, err := e.db.GetBlob(ctx, name)
	if err != nil {
		return types.Signature{}, err
	}
	refs, err := e.db.Refs(ctx, name)
	if err != nil {
		return types.Signature{}, err
	}
	return types.Signature{Name: blob.Name, Digest: blob.Digest, Bytes: blob.Bytes, Chunks: refs}, nil
}

// Get returns the manifest for name, or types.ErrNotFound when absent.
func (e *Engine) Get(ctx context.Context, name string) (types.Blob, error) {
	name = textutil.NormalizeName(name)
	if !config.ValidName(name) {
		return types.Blob{}, types.ErrInvalid
	}
	return e.db.GetBlob(ctx, name)
}

// List returns every manifest in creation order.
func (e *Engine) List(ctx context.Context) ([]types.Blob, error) {
	return e.db.ListBlobs(ctx)
}

// Get returns a chunk's catalog row, used by the detail view to render a single
// block without loading the whole manifest.
func (e *Engine) Chunk(ctx context.Context, id string) (types.Chunk, error) {
	return e.db.GetChunk(ctx, id)
}
