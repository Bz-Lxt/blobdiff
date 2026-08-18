package wal

import "encoding/json"

// EncodeJSON marshals v as a json.RawMessage suitable for Record.Body. Keeping
// the helper in the wal package means callers do not repeat the error handling
// boilerplate at every call site.
func EncodeJSON(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return raw
}

// DecodeJSON unmarshals a record body into v.
func DecodeJSON(body json.RawMessage, v any) error {
	if len(body) == 0 {
		return nil
	}
	return json.Unmarshal(body, v)
}

// Dump renders the records at path as a slice of decoded bodies. It is used by
// the ops page to show the raw recovery log for inspection without exposing it
// as a public engine API.
type DumpEntry struct {
	Op    string          `json:"op"`
	Seq   uint64          `json:"seq"`
	Stamp string          `json:"stamp"`
	Body  json.RawMessage `json:"body"`
}

// Dump returns the decoded records at path.
func Dump(path string) ([]DumpEntry, error) {
	recs, err := ReplayFile(path)
	if err != nil {
		return nil, err
	}
	out := make([]DumpEntry, 0, len(recs))
	for _, rec := range recs {
		out = append(out, DumpEntry{Op: rec.Op, Seq: rec.Seq, Stamp: rec.Stamp, Body: rec.Body})
	}
	return out, nil
}

// Head returns the first record matching op, or false.
func Head(recs []Record, op string) (Record, bool) {
	for _, rec := range recs {
		if rec.Op == op {
			return rec, true
		}
	}
	return Record{}, false
}

// Tail returns the last record matching op, or false.
func Tail(recs []Record, op string) (Record, bool) {
	for i := len(recs) - 1; i >= 0; i-- {
		if recs[i].Op == op {
			return recs[i], true
		}
	}
	return Record{}, false
}
