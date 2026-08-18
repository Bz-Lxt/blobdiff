package store

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	"github.com/Bz-Lxt/blobdiff/clock"

	_ "modernc.org/sqlite"
)

// DB wraps the SQLite database that holds blob manifests, chunk references and
// the deduplicated chunk catalog. It pins the connection pool to a single
// writer so that the write-ahead semantics stay simple and the engine mutex
// is the only coarse lock the caller needs to reason about.
type DB struct {
	sql   *sql.DB
	clock clock.Clock
	path  string
}

// Open creates or reopens the database at path. The schema is applied
// idempotently and the journal mode is switched to WAL so that the SQLite file
// itself is crash-safe in addition to the application-level journal.
func Open(path string, clk clock.Clock) (*DB, error) {
	if clk == nil {
		clk = clock.Beijing{}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	for _, pragma := range []string{
		`PRAGMA journal_mode=WAL`,
		`PRAGMA synchronous=NORMAL`,
		`PRAGMA foreign_keys=ON`,
		`PRAGMA busy_timeout=5000`,
	} {
		if _, err := sqlDB.Exec(pragma); err != nil {
			_ = sqlDB.Close()
			return nil, err
		}
	}
	if _, err := sqlDB.Exec(schemaSQL); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &DB{sql: sqlDB, clock: clk, path: path}, nil
}

// Close releases the database handle.
func (db *DB) Close() error {
	if db == nil || db.sql == nil {
		return nil
	}
	return db.sql.Close()
}

// SQL exposes the underlying *sql.DB for callers that need a custom query.
func (db *DB) SQL() *sql.DB { return db.sql }

// Clock returns the clock the store was opened with.
func (db *DB) Clock() clock.Clock { return db.clock }

// Path returns the database file location.
func (db *DB) Path() string { return db.path }

// SetMeta upserts a key/value pair into the meta table.
func (db *DB) SetMeta(ctx context.Context, key, value string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO meta(key,value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// Meta returns the value for key, or the empty string when absent.
func (db *DB) Meta(ctx context.Context, key string) (string, error) {
	var v string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

// AllMeta returns every key/value pair in the meta table.
func (db *DB) AllMeta(ctx context.Context) (map[string]string, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT key, value FROM meta`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// Checkpoint forces WAL contents into the main database file. The engine calls
// this after a compaction so the on-disk size reflects the durable state.
func (db *DB) Checkpoint(ctx context.Context) error {
	_, err := db.sql.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	return err
}
