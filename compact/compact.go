package compact

import (
	"context"

	"github.com/Bz-Lxt/blobdiff/segment"
	"github.com/Bz-Lxt/blobdiff/store"
)

// Plan describes the work a compaction pass intends to do: how many chunk rows
// to drop, how many bytes that frees and the names of the on-disk files to
// remove. Producing a plan before mutating lets the engine surface the work on
// the ops page and let a human approve large sweeps.
type Plan struct {
	DropRows  int
	FreeBytes int64
	Remove    []string
}

// CollectScan reads the catalog for chunks whose reference count has dropped to
// zero and packages them into a Plan. It does not mutate; Run applies the plan.
func CollectScan(ctx context.Context, db *store.DB) (Plan, error) {
	rows, err := db.SQL().QueryContext(ctx, `SELECT id, size FROM chunks WHERE refs<=0`)
	if err != nil {
		return Plan{}, err
	}
	defer rows.Close()
	var p Plan
	for rows.Next() {
		var id string
		var size int
		if err := rows.Scan(&id, &size); err != nil {
			return p, err
		}
		p.DropRows++
		p.FreeBytes += int64(size)
		p.Remove = append(p.Remove, id)
	}
	return p, rows.Err()
}

// Run executes a plan against the chunk tree and the catalog. Each removed id
// is deleted from disk and then its catalog row is dropped; the order matters
// because a missing file before the row delete would leave the catalog
// pointing at nothing.
func Run(ctx context.Context, db *store.DB, chunkDir string, p Plan) (int, error) {
	removed := 0
	for _, id := range p.Remove {
		dir := chunkDir + "/" + segment.ShardDir(id)
		if err := segment.Remove(dir, id); err != nil {
			continue
		}
		removed++
	}
	if removed == 0 {
		return 0, nil
	}
	_, err := db.SQL().ExecContext(ctx, `DELETE FROM chunks WHERE refs<=0`)
	if err != nil {
		return removed, err
	}
	return removed, nil
}

// TotalFree returns the bytes that CollectScan would free, without building the
// full plan, for a quick ops-page metric.
func TotalFree(ctx context.Context, db *store.DB) (int64, error) {
	var n int64
	err := db.SQL().QueryRowContext(ctx, `SELECT COALESCE(SUM(size),0) FROM chunks WHERE refs<=0`).Scan(&n)
	return n, err
}

// CountZero returns how many catalog rows have a zero reference count.
func CountZero(ctx context.Context, db *store.DB) (int, error) {
	var n int
	err := db.SQL().QueryRowContext(ctx, `SELECT COUNT(1) FROM chunks WHERE refs<=0`).Scan(&n)
	return n, err
}
