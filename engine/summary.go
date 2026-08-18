package engine

import (
	"context"

	"github.com/Bz-Lxt/blobdiff/catalog"
	"github.com/Bz-Lxt/blobdiff/compact"
	"github.com/Bz-Lxt/blobdiff/cursor"
	"github.com/Bz-Lxt/blobdiff/types"
)

// Summary folds every manifest and its chunk references into the aggregate the
// list view shows at a glance. The per-blob chunk slices are fetched lazily so
// a store with many small blobs does not pay to load them all before the first
// number is computed.
func (e *Engine) Summary(ctx context.Context) (catalog.Summary, error) {
	blobs, err := e.db.ListBlobs(ctx)
	if err != nil {
		return catalog.Summary{}, err
	}
	return catalog.Summarize(blobs, func(b types.Blob) []types.Chunk {
		refs, err := e.db.Refs(ctx, b.Name)
		if err != nil {
			return nil
		}
		return refs
	}), nil
}

// CompactReport builds a fragmentation report from the catalog without touching
// the chunk files. The ops page renders it so an operator can decide whether a
// reclaim is worth running now.
func (e *Engine) CompactReport(ctx context.Context) (compact.Report, error) {
	rows, err := compact.ScanRows(ctx, e.db)
	if err != nil {
		return compact.Report{}, err
	}
	return compact.BuildReport(rows), nil
}

// Scan returns the structural scan of a blob's chunk references: the gaps,
// runs and distinct block count the detail view collapses for display.
func (e *Engine) Scan(ctx context.Context, name string) (cursor.Scan, error) {
	refs, err := e.db.Refs(ctx, name)
	if err != nil {
		return cursor.Scan{}, err
	}
	return cursor.ScanChunks(refs), nil
}
