package wal

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
)

// Magic marks the start of every journal frame so that a partially truncated
// file can be replayed safely: frames whose magic does not match stop the
// replay rather than producing garbage records.
const Magic uint32 = 0x42444C46 // "BDLF"

// Record is a single write-ahead entry. Op identifies the logical operation
// (ingest, apply, ...), Seq is the monotonic sequence assigned by the journal,
// Body carries the operation payload and Stamp is the business timestamp at
// which the operation was first attempted.
type Record struct {
	Op    string          `json:"op"`
	Seq   uint64          `json:"seq"`
	Body  json.RawMessage `json:"body"`
	Stamp string          `json:"stamp"`
}

// Encode frames rec as magic + length + JSON payload. The length prefix lets
// the replay scanner skip a damaged frame instead of reading past the end.
func Encode(rec Record) ([]byte, error) {
	payload, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(buf[0:4], Magic)
	binary.BigEndian.PutUint32(buf[4:8], uint32(len(payload)))
	copy(buf[8:], payload)
	return buf, nil
}

// Decode inverts Encode. It checks the magic and the length against the actual
// frame size so a caller cannot hand it a truncated slice.
func Decode(frame []byte) (Record, error) {
	if len(frame) < 8 {
		return Record{}, fmt.Errorf("short frame")
	}
	if binary.BigEndian.Uint32(frame[0:4]) != Magic {
		return Record{}, fmt.Errorf("bad magic")
	}
	n := binary.BigEndian.Uint32(frame[4:8])
	if int(n) != len(frame)-8 {
		return Record{}, fmt.Errorf("length mismatch")
	}
	var rec Record
	if err := json.Unmarshal(frame[8:], &rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// FrameSize reports how many bytes Encode will produce for a payload of n bytes.
func FrameSize(n int) int { return 8 + n }

// IsOp reports whether rec carries the given operation name.
func (r Record) IsOp(op string) bool { return r.Op == op }

// HasBody reports whether the record carries a non-empty payload.
func (r Record) HasBody() bool { return len(r.Body) > 0 }
