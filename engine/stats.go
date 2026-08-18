package engine

import (
	"context"

	"github.com/Bz-Lxt/blobdiff/event"
	"github.com/Bz-Lxt/blobdiff/segment"
	"github.com/Bz-Lxt/blobdiff/types"
)

// Stats returns the aggregate counters for the ops page. DedupBytes is the
// deduplicated chunk footprint on disk minus the logical byte total, a positive
// value meaning the tree is storing blocks more than once across blobs.
func (e *Engine) Stats() types.Stats {
	ctx := context.Background()
	blobs, _ := e.db.CountBlobs(ctx)
	chunks, _ := e.db.CountChunks(ctx)
	chunkBytes, _ := e.db.ChunkBytes(ctx)
	totalBytes, _ := e.db.TotalBytes(ctx)
	return types.Stats{
		Blobs:      blobs,
		Chunks:     chunks,
		Bytes:      totalBytes,
		DedupBytes: chunkBytes,
		Counters:   mapOfInt(e.metric.Snapshot()),
	}
}

// Events returns the recent activity ring.
func (e *Engine) Events() []event.Event { return e.events.List() }

// RecentErrors returns the events that carry an error category, the recent
// errors view on the ops page.
func (e *Engine) RecentErrors() []event.Event {
	return event.FilterErr(e.events.List())
}

// BlobDetail bundles a manifest with its chunk references and the on-disk bytes,
// the payload the detail view renders. It deliberately computes the body lazily
// so listing blobs does not read every chunk file.
func (e *Engine) BlobDetail(ctx context.Context, name string) (types.Blob, []types.Chunk, error) {
	blob, err := e.Get(ctx, name)
	if err != nil {
		return types.Blob{}, nil, err
	}
	refs, err := e.db.Refs(ctx, name)
	if err != nil {
		return types.Blob{}, nil, err
	}
	return blob, refs, nil
}

// TreeSize returns the total byte size of the chunk tree on disk.
func (e *Engine) TreeSize() int64 {
	n, _ := segment.TotalBytes(e.ChunkDir())
	return n
}

// TreeCount returns the number of chunk files on disk.
func (e *Engine) TreeCount() int {
	n, _ := segment.Count(e.ChunkDir())
	return n
}

func mapOfInt(m map[string]int64) map[string]int {
	out := make(map[string]int, len(m))
	for k, v := range m {
		out[k] = int(v)
	}
	return out
}
