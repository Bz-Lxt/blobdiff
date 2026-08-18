package store

import (
	"context"
	"database/sql"
	"errors"
)

// MetaCursor ranges over the meta table without materializing it.
type MetaCursor struct {
	rows *sql.Rows
}

// ScanMeta opens a cursor over the meta table ordered by key.
func (db *DB) ScanMeta(ctx context.Context) (*MetaCursor, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT key, value FROM meta ORDER BY key`)
	if err != nil {
		return nil, err
	}
	return &MetaCursor{rows: rows}, nil
}

// Next advances the cursor and reports whether another row is available.
func (c *MetaCursor) Next() bool {
	if c == nil || c.rows == nil {
		return false
	}
	return c.rows.Next()
}

// Pair returns the key and value at the cursor.
func (c *MetaCursor) Pair() (string, string, error) {
	var k, v string
	if err := c.rows.Scan(&k, &v); err != nil {
		return "", "", err
	}
	return k, v, nil
}

// Close releases the cursor.
func (c *MetaCursor) Close() error {
	if c == nil || c.rows == nil {
		return nil
	}
	return c.rows.Close()
}

// Err returns any error from the last Next call.
func (c *MetaCursor) Err() error {
	if c == nil || c.rows == nil {
		return nil
	}
	return c.rows.Err()
}

// DeleteMeta removes a key, returning whether it existed.
func (db *DB) DeleteMeta(ctx context.Context, key string) (bool, error) {
	res, err := db.sql.ExecContext(ctx, `DELETE FROM meta WHERE key=?`, key)
	if err != nil {
		return false, err
	}
	aff, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return aff > 0, nil
}

// MetaKeys returns just the keys in the meta table.
func (db *DB) MetaKeys(ctx context.Context) ([]string, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT key FROM meta ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// MetaHas reports whether a key exists in the meta table.
func (db *DB) MetaHas(ctx context.Context, key string) (bool, error) {
	var tmp string
	err := db.sql.QueryRowContext(ctx, `SELECT key FROM meta WHERE key=?`, key).Scan(&tmp)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
