package store

// schemaSQL declares the durable tables. They are created idempotently on every
// Open so a fresh data directory and an existing one follow the same path.
const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta(
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS chunks(
	id TEXT PRIMARY KEY,
	size INTEGER NOT NULL,
	weak INTEGER NOT NULL,
	strong TEXT NOT NULL,
	refs INTEGER NOT NULL DEFAULT 0,
	created TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_chunks_strong ON chunks(strong);
CREATE TABLE IF NOT EXISTS blobs(
	name TEXT PRIMARY KEY,
	digest TEXT NOT NULL,
	chunks INTEGER NOT NULL,
	bytes INTEGER NOT NULL,
	status TEXT NOT NULL,
	created TEXT NOT NULL,
	updated TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS chunk_refs(
	blob_name TEXT NOT NULL,
	ord INTEGER NOT NULL,
	chunk_id TEXT NOT NULL,
	strong TEXT NOT NULL,
	weak INTEGER NOT NULL,
	size INTEGER NOT NULL,
	PRIMARY KEY(blob_name, ord)
);
CREATE INDEX IF NOT EXISTS idx_refs_blob ON chunk_refs(blob_name);
CREATE INDEX IF NOT EXISTS idx_refs_chunk ON chunk_refs(chunk_id);
`
