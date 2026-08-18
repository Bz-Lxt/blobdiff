package engine

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/blobdiff/clock"
	"github.com/Bz-Lxt/blobdiff/config"
	"github.com/Bz-Lxt/blobdiff/event"
	"github.com/Bz-Lxt/blobdiff/segment"
	"github.com/Bz-Lxt/blobdiff/textutil"
	"github.com/Bz-Lxt/blobdiff/types"
	"github.com/Bz-Lxt/blobdiff/wal"
)

// deleteEvent is the journaled payload of a Delete. Replay re-applies the
// reclamation so a crash between the journal append and the manifest delete does
// not leave a dangling row whose chunk files were already removed.
type deleteEvent struct {
	Name string `json:"name"`
}

// Delete removes a blob manifest and decrements the reference count of every
// block it referenced. A block whose count drops to zero is reclaimed: its
// catalog row is deleted and its segment file is removed. The operation is
// journaled before the manifest delete so the reclamation survives a crash and
// is redone idempotently on the next Open.
//
// Deleting an absent name is not an error: it returns the zero Blob and nil so
// a caller can issue a delete as a "make sure it is gone" without first probing.
func (e *Engine) Delete(ctx context.Context, name string) (types.Blob, error) {
	if err := ctx.Err(); err != nil {
		return types.Blob{}, types.ErrCanceled
	}
	name = textutil.NormalizeName(name)
	if !config.ValidName(name) {
		return types.Blob{}, types.ErrInvalid
	}
	if !e.quota.Acquire() {
		return types.Blob{}, types.ErrQuota
	}
	defer e.quota.Release()

	blob, err := e.db.GetBlob(ctx, name)
	if err != nil {
		if err == types.ErrNotFound {
			return types.Blob{}, nil
		}
		e.publishErr("delete", name, "lookup", err)
		return types.Blob{}, err
	}
	refs, err := e.db.Refs(ctx, name)
	if err != nil {
		e.publishErr("delete", name, "refs", err)
		return types.Blob{}, err
	}
	payload, _ := json.Marshal(deleteEvent{Name: name})
	now := clock.Format(e.clock.Now())
	if err := e.wal.Append(wal.Record{Op: "delete", Body: payload, Stamp: now}); err != nil {
		e.publishErr("delete", name, "wal append", err)
		return types.Blob{}, err
	}
	reclaimed := e.reclaimRefs(ctx, refs)
	if err := e.db.DeleteBlob(ctx, name); err != nil {
		e.publishErr("delete", name, "commit", err)
		return types.Blob{}, err
	}
	e.metric.Add("deletes", 1)
	e.metric.Add("reclaimed", int64(reclaimed))
	e.metric.Add("bytes_deleted", blob.Bytes)
	e.events.Publish(event.Event{Kind: "delete", ID: name, Note: segment.HumanSize(blob.Bytes), Stamp: now})
	return blob, nil
}

// reclaimRefs decrements the reference count of every block in refs and removes
// the segment file for any block whose count reaches zero. It returns the number
// of files removed so the caller can record it. A missing file is tolerated
// because a concurrent compact may have already swept it.
func (e *Engine) reclaimRefs(ctx context.Context, refs []types.Chunk) int {
	removed := 0
	for _, c := range refs {
		gone, err := e.db.ReleaseChunk(ctx, c.Strong)
		if err != nil || !gone {
			continue
		}
		dir := e.ChunkDir() + "/" + segment.ShardDir(c.Strong)
		if err := segment.Remove(dir, c.Strong); err == nil {
			removed++
		}
		// The bloom filter is counting-free, so it cannot forget a single id
		// without risking false negatives for other ids. A stale entry only ever
		// forces a catalog probe, which correctly reports the row is gone.
	}
	return removed
}

// replayDelete re-applies a journaled delete. It is idempotent: if the manifest
// was already removed, the ref lookup returns nothing and the manifest delete
// is a no-op. Reference counts that were already decremented are guarded by the
// refs>0 condition in ReleaseChunk, so a second replay does not drop below zero.
func (e *Engine) replayDelete(ctx context.Context, body json.RawMessage) error {
	var ev deleteEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return err
	}
	refs, err := e.db.Refs(ctx, ev.Name)
	if err != nil {
		return err
	}
	e.reclaimRefs(ctx, refs)
	return e.db.DeleteBlob(ctx, ev.Name)
}

// Exists reports whether a blob manifest is present under name. It does not
// touch the chunk tree, so it is cheap enough to use as a guard before Ingest.
func (e *Engine) Exists(ctx context.Context, name string) (bool, error) {
	name = textutil.NormalizeName(name)
	if !config.ValidName(name) {
		return false, types.ErrInvalid
	}
	_, err := e.db.GetBlob(ctx, name)
	if err == types.ErrNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// Names returns the manifest names in creation order. It is the list view the
// ops page renders without pulling the full manifest columns.
func (e *Engine) Names(ctx context.Context) ([]string, error) {
	rows, err := e.db.SQL().QueryContext(ctx, `SELECT name FROM blobs ORDER BY created, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// ListByStatus returns the manifests whose status matches status. An empty
// status returns every manifest, matching the unfiltered list view.
func (e *Engine) ListByStatus(ctx context.Context, status string) ([]types.Blob, error) {
	if status == "" {
		return e.db.ListBlobs(ctx)
	}
	rows, err := e.db.SQL().QueryContext(ctx,
		`SELECT name,digest,chunks,bytes,status,created,updated FROM blobs WHERE status=? ORDER BY created, name`,
		status)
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

// Earliest returns the manifest with the smallest creation stamp, or
// types.ErrNotFound when the store is empty.
func (e *Engine) Earliest(ctx context.Context) (types.Blob, error) {
	var b types.Blob
	err := e.db.SQL().QueryRowContext(ctx,
		`SELECT name,digest,chunks,bytes,status,created,updated FROM blobs ORDER BY created, name LIMIT 1`).
		Scan(&b.Name, &b.Digest, &b.Chunks, &b.Bytes, &b.Status, &b.Created, &b.Updated)
	if err != nil {
		return types.Blob{}, types.ErrNotFound
	}
	return b, nil
}

// Latest returns the manifest with the largest updated stamp, or
// types.ErrNotFound when the store is empty.
func (e *Engine) Latest(ctx context.Context) (types.Blob, error) {
	var b types.Blob
	err := e.db.SQL().QueryRowContext(ctx,
		`SELECT name,digest,chunks,bytes,status,created,updated FROM blobs ORDER BY updated DESC, name DESC LIMIT 1`).
		Scan(&b.Name, &b.Digest, &b.Chunks, &b.Bytes, &b.Status, &b.Created, &b.Updated)
	if err != nil {
		return types.Blob{}, types.ErrNotFound
	}
	return b, nil
}
