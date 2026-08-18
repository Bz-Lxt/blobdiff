package engine

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/Bz-Lxt/blobdiff/bloom"
	"github.com/Bz-Lxt/blobdiff/bufpool"
	"github.com/Bz-Lxt/blobdiff/clock"
	"github.com/Bz-Lxt/blobdiff/config"
	"github.com/Bz-Lxt/blobdiff/event"
	"github.com/Bz-Lxt/blobdiff/metric"
	"github.com/Bz-Lxt/blobdiff/quota"
	"github.com/Bz-Lxt/blobdiff/store"
	"github.com/Bz-Lxt/blobdiff/types"
	"github.com/Bz-Lxt/blobdiff/wal"
)

// Engine is the rsync-style chunked-deduplication core. An open instance owns a
// SQLite database, a write-ahead journal and a content-addressed chunk tree.
// Every mutating operation is journaled before it is committed to the
// database, so a process killed mid-flight recovers on the next Open.
type Engine struct {
	mu     sync.Mutex
	cfg    config.Config
	db     *store.DB
	wal    *wal.Journal
	clock  clock.Clock
	pool   *bufpool.Pool
	bloom  *bloom.Filter
	quota  *quota.Counter
	metric *metric.Counters
	events *event.Bus
}

// Open prepares the data directory and replays any pending journal records
// into the database. The returned engine is safe for concurrent use.
func Open(cfg config.Config) (*Engine, error) {
	cfg, err := config.Normalize(cfg)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.Dir, 0o755); err != nil {
		return nil, err
	}
	clk := clock.Beijing{}
	db, err := store.Open(filepath.Join(cfg.Dir, "diff.sqlite"), clk)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(filepath.Join(cfg.Dir, "journal.wal"))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	e := &Engine{
		cfg: cfg, db: db, wal: j, clock: clk,
		pool:   bufpool.New(cfg.ChunkSize),
		bloom:  bloom.New(1<<15, 5),
		quota:  quota.New(cfg.Quota),
		metric: metric.New(),
		events: event.New(128),
	}
	if err := e.seedBloom(context.Background()); err != nil {
		_ = e.Close()
		return nil, err
	}
	if err := e.replay(); err != nil {
		_ = e.Close()
		return nil, err
	}
	if err := db.SetMeta(context.Background(), "schema", "1"); err != nil {
		_ = e.Close()
		return nil, err
	}
	return e, nil
}

// Close releases the journal and database handles.
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	_ = e.wal.Close()
	return e.db.Close()
}

// Clock returns the engine's clock.
func (e *Engine) Clock() clock.Clock { return e.clock }

// Config returns the normalized configuration.
func (e *Engine) Config() config.Config { return e.cfg }

// ChunkDir returns the on-disk chunk tree location.
func (e *Engine) ChunkDir() string { return filepath.Join(e.cfg.Dir, "chunk") }

// JournalPath returns the write-ahead journal location.
func (e *Engine) JournalPath() string { return e.wal.Path() }

// seedBloom warms the in-memory chunk cache from the catalog so that the first
// Ingest on a warm directory does not pay a SQLite probe per block.
func (e *Engine) seedBloom(ctx context.Context) error {
	ids, err := e.scanChunkIDs(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		e.bloom.Add(id)
	}
	return nil
}

func (e *Engine) scanChunkIDs(ctx context.Context) ([]string, error) {
	rows, err := e.db.SQL().QueryContext(ctx, `SELECT id FROM chunks`)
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

// replay re-applies journaled operations whose commit did not make it to the
// database before the previous process exited. Each op is idempotent: an
// upsert on the manifest and a reference-count bump on the catalog both leave
// existing rows unchanged when replayed a second time.
func (e *Engine) replay() error {
	recs, err := wal.ReplayFile(e.wal.Path())
	if err != nil {
		return err
	}
	ctx := context.Background()
	for _, rec := range recs {
		switch rec.Op {
		case "ingest":
			if err := e.replayIngest(ctx, rec.Body); err != nil {
				return err
			}
		case "apply":
			if err := e.replayApply(ctx, rec.Body); err != nil {
				return err
			}
		case "delete":
			if err := e.replayDelete(ctx, rec.Body); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *Engine) replayIngest(ctx context.Context, body json.RawMessage) error {
	var ev ingestEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return err
	}
	if exists, err := e.db.HasChunk(ctx, ev.Digest); err != nil {
		return err
	} else if exists {
		// manifest already committed, nothing to redo
	}
	if err := e.db.PutBlob(ctx, ev.Blob); err != nil {
		return err
	}
	return e.db.PutRefs(ctx, ev.Blob.Name, ev.Chunks)
}

func (e *Engine) replayApply(ctx context.Context, body json.RawMessage) error {
	var ev applyEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return err
	}
	if err := e.db.PutBlob(ctx, ev.Blob); err != nil {
		return err
	}
	return e.db.PutRefs(ctx, ev.Blob.Name, ev.Chunks)
}

// publishErr records a failure event for the recent-errors view. It never
// returns an error so callers can use it in a defer-less cleanup path.
func (e *Engine) publishErr(op, id, note string, err error) {
	if err == nil {
		return
	}
	e.events.Publish(event.Event{Kind: op, ID: id, Note: note, Err: types.Classify(err), Stamp: clock.Format(e.clock.Now())})
}

// wrapCancel maps a context error onto the public ErrCanceled sentinel so
// callers can assert identity without depending on the stdlib context package.
func wrapCancel(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return types.ErrCanceled
	}
	return err
}
