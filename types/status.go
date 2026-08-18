package types

// OpKind enumerates the operations recorded in the write-ahead journal and the
// public HTTP endpoints. Keeping the set in one place lets the WAL, the engine
// and the event bus agree on spelling without importing each other.
type OpKind string

const (
	OpIngest     OpKind = "ingest"
	OpApply      OpKind = "apply"
	OpDelete     OpKind = "delete"
	OpVerify     OpKind = "verify"
	OpCompact    OpKind = "compact"
	OpCheckpoint OpKind = "checkpoint"
)

// Status names a blob lifecycle state shown on the detail view.
const (
	StatusIngested = "ingested"
	StatusApplied  = "applied"
	StatusVerified = "verified"
	StatusStale    = "stale"
)

// IsTerminal reports whether a status will not transition further without a new
// write, which lets the ops page render terminal rows differently.
func IsTerminal(status string) bool {
	switch status {
	case StatusIngested, StatusApplied, StatusVerified:
		return true
	default:
		return false
	}
}

// KindOf returns the op kind for an event entry.
func KindOf(op OpKind) string { return string(op) }
