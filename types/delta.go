package types

// DeltaOpKind tags a single delta instruction.
type DeltaOpKind string

const (
	OpCopy    DeltaOpKind = "copy"
	OpLiteral DeltaOpKind = "literal"
)

// DeltaOp is one instruction in a delta. A copy references an existing content
// address; a literal carries inline bytes for blocks that did not match any
// signature entry, which is the only data a receiver actually needs to fetch.
type DeltaOp struct {
	Kind   DeltaOpKind `json:"kind"`
	Strong string      `json:"strong,omitempty"`
	Weak   uint32      `json:"weak,omitempty"`
	Size   int         `json:"size,omitempty"`
	Data   []byte      `json:"data,omitempty"`
}

// Delta is the result of diffing a new body against an old signature. Apply
// consumes it to reconstruct and persist a blob without re-transmitting blocks
// the receiver already has.
type Delta struct {
	Name   string    `json:"name"`
	Digest string    `json:"digest"`
	Bytes  int64     `json:"bytes"`
	Ops    []DeltaOp `json:"ops"`
}

// Copies returns the count of instructions that reference an existing chunk.
func (d Delta) Copies() int {
	n := 0
	for _, op := range d.Ops {
		if op.Kind == OpCopy {
			n++
		}
	}
	return n
}

// Literals returns the count of instructions carrying fresh bytes.
func (d Delta) Literals() int {
	n := 0
	for _, op := range d.Ops {
		if op.Kind == OpLiteral {
			n++
		}
	}
	return n
}

// LiteralBytes returns how many fresh bytes a receiver must absorb.
func (d Delta) LiteralBytes() int64 {
	var n int64
	for _, op := range d.Ops {
		if op.Kind == OpLiteral {
			n += int64(len(op.Data))
		}
	}
	return n
}

// Ratio returns the fraction of instructions that are copies. A value of 1
// means the new body is fully covered by existing chunks.
func (d Delta) Ratio() float64 {
	if len(d.Ops) == 0 {
		return 0
	}
	return float64(d.Copies()) / float64(len(d.Ops))
}

// Walk calls fn for every instruction in order so callers can fold a delta
// without allocating a slice copy.
func (d Delta) Walk(fn func(DeltaOp) error) error {
	for _, op := range d.Ops {
		if err := fn(op); err != nil {
			return err
		}
	}
	return nil
}
