package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Bz-Lxt/blobdiff/types"
)

// PutChunk inserts a deduplicated chunk catalog row. If the chunk already exists
// the reference count is incremented and the existing row is kept, which is how
// two blobs that share a tail end up storing the block only once on disk.
func (db *DB) PutChunk(ctx context.Context, c types.Chunk, created string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO chunks(id,size,weak,strong,refs,created)
		VALUES(?,?,?,?,1,?)
		ON CONFLICT(id) DO UPDATE SET refs=chunks.refs+1`, c.Strong, c.Size, int64(c.Weak), c.Strong, created)
	return err
}

// GetChunk returns the catalog row for an id, or types.ErrNotFound.
func (db *DB) GetChunk(ctx context.Context, id string) (types.Chunk, error) {
	var c types.Chunk
	var refs int
	err := db.sql.QueryRowContext(ctx, `SELECT id,size,weak,strong,refs FROM chunks WHERE id=?`, id).
		Scan(&c.Strong, &c.Size, &c.Weak, &c.Strong, &refs)
	if errors.Is(err, sql.ErrNoRows) {
		return c, types.ErrNotFound
	}
	return c, err
}

// HasChunk reports whether a chunk catalog row exists for id.
func (db *DB) HasChunk(ctx context.Context, id string) (bool, error) {
	var tmp string
	err := db.sql.QueryRowContext(ctx, `SELECT id FROM chunks WHERE id=?`, id).Scan(&tmp)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// CountChunks returns the number of distinct catalog rows.
func (db *DB) CountChunks(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM chunks`).Scan(&n)
	return n, err
}

// ChunkBytes sums the size column across the catalog, which is the deduplicated
// byte footprint shown on the ops page.
func (db *DB) ChunkBytes(ctx context.Context) (int64, error) {
	var n int64
	err := db.sql.QueryRowContext(ctx, `SELECT COALESCE(SUM(size),0) FROM chunks`).Scan(&n)
	return n, err
}

// ReleaseChunk decrements the reference count of a chunk and deletes the row
// when it drops to zero. The engine calls this during reclaim; the caller is
// responsible for removing the on-disk segment file once this returns true.
func (db *DB) ReleaseChunk(ctx context.Context, id string) (bool, error) {
	res, err := db.sql.ExecContext(ctx, `UPDATE chunks SET refs=refs-1 WHERE id=? AND refs>0`, id)
	if err != nil {
		return false, err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return false, nil
	}
	_, err = db.sql.ExecContext(ctx, `DELETE FROM chunks WHERE id=? AND refs<=0`, id)
	if err != nil {
		return false, err
	}
	var refs int
	err = db.sql.QueryRowContext(ctx, `SELECT refs FROM chunks WHERE id=?`, id).Scan(&refs)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	return refs <= 0, err
}

// PutRefs replaces the ordered chunk references for a blob in one transaction.
// Existing references for the blob are cleared first so re-ingesting the same
// name with different content does not leave stale ordinals behind.
func (db *DB) PutRefs(ctx context.Context, blobName string, refs []types.Chunk) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM chunk_refs WHERE blob_name=?`, blobName); err != nil {
		_ = tx.Rollback()
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO chunk_refs(blob_name,ord,chunk_id,strong,weak,size) VALUES(?,?,?,?,?,?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()
	for _, c := range refs {
		if _, err := stmt.ExecContext(ctx, blobName, c.Ord, c.Strong, c.Strong, int64(c.Weak), c.Size); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// Refs returns the ordered chunk references for a blob.
func (db *DB) Refs(ctx context.Context, blobName string) ([]types.Chunk, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT ord,chunk_id,strong,weak,size FROM chunk_refs
		WHERE blob_name=? ORDER BY ord`, blobName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Chunk
	for rows.Next() {
		var c types.Chunk
		var weak int64
		if err := rows.Scan(&c.Ord, &c.Strong, &c.Strong, &weak, &c.Size); err != nil {
			return nil, err
		}
		c.Weak = uint32(weak)
		out = append(out, c)
	}
	return out, rows.Err()
}
