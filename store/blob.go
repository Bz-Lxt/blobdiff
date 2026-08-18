package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Bz-Lxt/blobdiff/types"
)

// PutBlob upserts a blob manifest. It is the commit point for an Ingest or
// Apply: once the row exists the blob is visible to readers.
func (db *DB) PutBlob(ctx context.Context, b types.Blob) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO blobs(name,digest,chunks,bytes,status,created,updated)
		VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(name) DO UPDATE SET
			digest=excluded.digest, chunks=excluded.chunks, bytes=excluded.bytes,
			status=excluded.status, updated=excluded.updated`,
		b.Name, b.Digest, b.Chunks, b.Bytes, b.Status, b.Created, b.Updated)
	return err
}

// GetBlob returns the manifest for name, or types.ErrNotFound.
func (db *DB) GetBlob(ctx context.Context, name string) (types.Blob, error) {
	var b types.Blob
	err := db.sql.QueryRowContext(ctx, `SELECT name,digest,chunks,bytes,status,created,updated
		FROM blobs WHERE name=?`, name).Scan(
		&b.Name, &b.Digest, &b.Chunks, &b.Bytes, &b.Status, &b.Created, &b.Updated)
	if errors.Is(err, sql.ErrNoRows) {
		return b, types.ErrNotFound
	}
	return b, err
}

// ListBlobs returns every manifest ordered by creation time.
func (db *DB) ListBlobs(ctx context.Context) ([]types.Blob, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT name,digest,chunks,bytes,status,created,updated
		FROM blobs ORDER BY created, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Blob
	for rows.Next() {
		var b types.Blob
		if err := rows.Scan(&b.Name, &b.Digest, &b.Chunks, &b.Bytes, &b.Status, &b.Created, &b.Updated); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// DeleteBlob removes a manifest and its chunk references. Chunk catalog rows
// are left in place; reference counts are decremented separately so the engine
// can decide when to reclaim bytes.
func (db *DB) DeleteBlob(ctx context.Context, name string) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM chunk_refs WHERE blob_name=?`, name); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM blobs WHERE name=?`, name); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// CountBlobs returns the number of stored manifests.
func (db *DB) CountBlobs(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM blobs`).Scan(&n)
	return n, err
}

// TotalBytes sums the bytes column across every manifest.
func (db *DB) TotalBytes(ctx context.Context) (int64, error) {
	var n int64
	err := db.sql.QueryRowContext(ctx, `SELECT COALESCE(SUM(bytes),0) FROM blobs`).Scan(&n)
	return n, err
}

// TouchStatus updates only the status and updated columns, used after Verify.
func (db *DB) TouchStatus(ctx context.Context, name, status, updated string) error {
	_, err := db.sql.ExecContext(ctx, `UPDATE blobs SET status=?, updated=? WHERE name=?`, status, updated, name)
	return err
}
