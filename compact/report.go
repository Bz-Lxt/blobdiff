package compact

import (
	"context"
	"sort"

	"github.com/Bz-Lxt/blobdiff/store"
)

// Row is a catalog chunk read for analysis. It mirrors enough of the chunks
// table to compute a fragmentation report without exposing the storage layer.
type Row struct {
	ID     string
	Size   int
	Refs   int
	Strong string
	Weak   uint32
}

// ScanRows reads the catalog chunk table into a flat slice for offline
// analysis. The caller owns the returned slice; a large catalog produces a
// large slice, so the ops page should prefer the aggregate accessors below.
func ScanRows(ctx context.Context, db *store.DB) ([]Row, error) {
	rows, err := db.SQL().QueryContext(ctx, `SELECT id, size, refs, strong, weak FROM chunks`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Row
	for rows.Next() {
		var r Row
		if err := rows.Scan(&r.ID, &r.Size, &r.Refs, &r.Strong, &r.Weak); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Report summarizes how fragmented the chunk tree has become. The engine shows
// it on the maintenance view so an operator can decide whether a reclaim is
// worth running now or can wait. Every field is derivable from the catalog
// alone, so producing the report never touches the chunk files.
type Report struct {
	Total       int
	Orphan      int
	Live        int
	TotalBytes  int64
	OrphanBytes int64
	ByRef       map[int]int
	HotRows     []Row
	ColdRows    []Row
}

// BuildReport folds a slice of rows into a Report. A row is orphaned when its
// reference count is zero and live otherwise; hot rows are the most-referenced
// blocks and cold rows are the least, which lets the ops page flag candidates
// for reclaim or relocation.
func BuildReport(rows []Row) Report {
	r := Report{ByRef: map[int]int{}}
	for _, row := range rows {
		r.Total++
		r.TotalBytes += int64(row.Size)
		r.ByRef[row.Refs]++
		if row.Refs <= 0 {
			r.Orphan++
			r.OrphanBytes += int64(row.Size)
		} else {
			r.Live++
		}
	}
	r.HotRows = topByRefs(rows, true, 8)
	r.ColdRows = topByRefs(rows, false, 8)
	return r
}

// topByRefs returns up to n rows sorted by reference count. Descending picks
// the hottest blocks; ascending picks the coldest, which are the prime reclaim
// candidates. The slice is a value copy so the caller can mutate it freely.
func topByRefs(rows []Row, descending bool, n int) []Row {
	if n <= 0 || len(rows) == 0 {
		return nil
	}
	tmp := make([]Row, len(rows))
	copy(tmp, rows)
	sort.Slice(tmp, func(i, j int) bool {
		if tmp[i].Refs != tmp[j].Refs {
			if descending {
				return tmp[i].Refs > tmp[j].Refs
			}
			return tmp[i].Refs < tmp[j].Refs
		}
		// tie-break by size so the report is deterministic across runs
		return tmp[i].Size > tmp[j].Size
	})
	if n > len(tmp) {
		n = len(tmp)
	}
	return tmp[:n]
}

// FragmentationScore is a number in [0, 1] describing how much of the tree is
// reclaimable dead weight. Zero means every block is referenced; one means the
// whole byte budget is orphaned. It is the single number the ops page surfaces
// to summarize the report.
func (r Report) FragmentationScore() float64 {
	if r.TotalBytes <= 0 {
		return 0
	}
	return float64(r.OrphanBytes) / float64(r.TotalBytes)
}

// LiveRatio returns live/total rows, guarding against an empty catalog.
func (r Report) LiveRatio() float64 {
	if r.Total == 0 {
		return 0
	}
	return float64(r.Live) / float64(r.Total)
}

// MeanRefs returns the average reference count across live rows. A value near
// one means little sharing; higher means more dedup benefit.
func (r Report) MeanRefs() float64 {
	if r.Live == 0 {
		return 0
	}
	var sum int
	for refs, count := range r.ByRef {
		if refs > 0 {
			sum += refs * count
		}
	}
	return float64(sum) / float64(r.Live)
}

// RefBuckets returns the reference-count histogram as two parallel slices
// (count value, how many rows have that count), sorted by count ascending. It
// is the shape a bar chart on the ops page consumes directly.
func (r Report) RefBuckets() ([]int, []int) {
	keys := make([]int, 0, len(r.ByRef))
	for k := range r.ByRef {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	values := make([]int, len(keys))
	for i, k := range keys {
		values[i] = r.ByRef[k]
	}
	return keys, values
}

// HotIDs returns the content addresses of the hottest blocks, the list the
// detail view uses to link into a chunk's catalog row.
func (r Report) HotIDs() []string {
	out := make([]string, 0, len(r.HotRows))
	for _, row := range r.HotRows {
		out = append(out, row.ID)
	}
	return out
}

// Merge folds another report into r. It is used when the ops page composes a
// per-shard report into a tree-wide summary.
func (r *Report) Merge(o Report) {
	r.Total += o.Total
	r.Orphan += o.Orphan
	r.Live += o.Live
	r.TotalBytes += o.TotalBytes
	r.OrphanBytes += o.OrphanBytes
	if r.ByRef == nil {
		r.ByRef = map[int]int{}
	}
	for k, v := range o.ByRef {
		r.ByRef[k] += v
	}
}

// RecommendReclaim reports whether a compaction pass is worth running. The rule
// is deliberately conservative: at least one orphaned block and at least one
// percent of the byte budget reclaimable, so maintenance does not churn the
// tree for negligible gains.
func (r Report) RecommendReclaim() bool {
	if r.Orphan == 0 || r.TotalBytes == 0 {
		return false
	}
	return r.FragmentationScore() >= 0.01
}
