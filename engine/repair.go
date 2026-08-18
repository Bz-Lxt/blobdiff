package engine

import (
	"context"

	"github.com/Bz-Lxt/blobdiff/clock"
	"github.com/Bz-Lxt/blobdiff/compact"
	"github.com/Bz-Lxt/blobdiff/event"
	"github.com/Bz-Lxt/blobdiff/repair"
	"github.com/Bz-Lxt/blobdiff/segment"
)

// Consistency runs a consistency scan over the chunk tree and the catalog,
// returning every orphan file or orphan row. It does not mutate.
func (e *Engine) Consistency(ctx context.Context) ([]repair.Orphan, error) {
	return repair.Scan(ctx, e.db, e.ChunkDir())
}

// Sweep removes every on-disk chunk file that has no catalog row, returning the
// number of files removed. Catalog rows without backing files are left in
// place so that a later repair can decide how to reconcile them.
func (e *Engine) Sweep(ctx context.Context) (int, error) {
	orphans, err := repair.Scan(ctx, e.db, e.ChunkDir())
	if err != nil {
		return 0, err
	}
	removed := repair.SweepOrphans(e.db, e.ChunkDir(), orphans)
	e.metric.Add("swept", int64(removed))
	e.events.Publish(event.Event{Kind: "sweep", Note: segment.HumanSize(int64(removed)), Stamp: clock.Format(e.clock.Now())})
	return removed, nil
}

// CompactPlan builds a compaction plan from the catalog without applying it,
// the read-only preview the ops page shows before a reclaim.
func (e *Engine) CompactPlan(ctx context.Context) (compact.Plan, error) {
	return compact.CollectScan(ctx, e.db)
}

// Compact applies a compaction plan: it deletes chunk files whose reference
// count has dropped to zero and then drops the matching catalog rows.
func (e *Engine) Compact(ctx context.Context) (int, error) {
	plan, err := compact.CollectScan(ctx, e.db)
	if err != nil {
		return 0, err
	}
	removed, err := compact.Run(ctx, e.db, e.ChunkDir(), plan)
	if err != nil {
		return removed, err
	}
	e.metric.Add("compacted", int64(removed))
	e.events.Publish(event.Event{Kind: "compact", Note: segment.HumanSize(int64(removed)), Stamp: clock.Format(e.clock.Now())})
	_ = e.db.Checkpoint(ctx)
	return removed, nil
}

// Checkpoint forces the SQLite WAL into the main file and stamps the meta
// table with the current business time, the maintenance hook behind the ops
// page.
func (e *Engine) Checkpoint(ctx context.Context) error {
	if err := e.db.Checkpoint(ctx); err != nil {
		return err
	}
	return e.db.SetMeta(ctx, "checkpoint", clock.Format(e.clock.Now()))
}

// FreeBytes returns how many bytes a compaction pass would reclaim right now.
func (e *Engine) FreeBytes(ctx context.Context) (int64, error) {
	return compact.TotalFree(ctx, e.db)
}

// ZeroChunkCount returns how many catalog rows have a zero reference count.
func (e *Engine) ZeroChunkCount(ctx context.Context) (int, error) {
	return compact.CountZero(ctx, e.db)
}
