package repair

import (
	"context"
	"path/filepath"

	"github.com/Bz-Lxt/blobdiff/segment"
	"github.com/Bz-Lxt/blobdiff/store"
)

// Orphan is a chunk file that exists on disk but has no catalog row, or a
// catalog row that has no backing file. The repair pass collects both shapes
// so the engine can reconcile them.
type Orphan struct {
	Kind   string // "file" or "row"
	Strong string
	Note   string
}

// Scan walks the chunk tree and the catalog and reports every mismatch. It is
// the consistency check the engine runs on demand and that the ops page can
// trigger through a maintenance endpoint.
func Scan(ctx context.Context, db *store.DB, chunkDir string) ([]Orphan, error) {
	fileStrongs, err := scanFiles(chunkDir)
	if err != nil {
		return nil, err
	}
	rowStrongs, err := scanRows(ctx, db)
	if err != nil {
		return nil, err
	}
	rowSet := toSet(rowStrongs)
	fileSet := toSet(fileStrongs)
	var out []Orphan
	for _, s := range fileStrongs {
		if !rowSet[s] {
			out = append(out, Orphan{Kind: "file", Strong: s, Note: "no catalog row"})
		}
	}
	for _, s := range rowStrongs {
		if !fileSet[s] {
			out = append(out, Orphan{Kind: "row", Strong: s, Note: "no backing file"})
		}
	}
	return out, nil
}

func scanFiles(chunkDir string) ([]string, error) {
	shards, err := segment.List(chunkDir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, shard := range shards {
		dir := filepath.Join(chunkDir, shard)
		names, err := segment.List(dir)
		if err != nil {
			continue
		}
		for _, name := range names {
			out = append(out, name)
		}
	}
	return out, nil
}

func scanRows(ctx context.Context, db *store.DB) ([]string, error) {
	rows, err := db.SQL().QueryContext(ctx, `SELECT id FROM chunks`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// SweepOrphans deletes every on-disk chunk file that has no catalog row. It is
// the reclaim half of repair; catalog rows without backing files are left in
// place because deleting a row would require knowing which blobs reference it.
func SweepOrphans(db *store.DB, chunkDir string, orphans []Orphan) int {
	removed := 0
	for _, o := range orphans {
		if o.Kind != "file" {
			continue
		}
		dir := filepath.Join(chunkDir, segment.ShardDir(o.Strong))
		if err := segment.Remove(dir, o.Strong); err == nil {
			removed++
		}
	}
	return removed
}

func toSet(xs []string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}
