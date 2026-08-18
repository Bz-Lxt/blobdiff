package catalog

// Statuses is the set of blob lifecycle states shown on the ops page.
var Statuses = []string{StatusIngested, StatusApplied, StatusVerified, StatusStale}

const (
	StatusIngested = "ingested"
	StatusApplied  = "applied"
	StatusVerified = "verified"
	StatusStale    = "stale"
)

// KnownStatus reports whether s is a registered lifecycle state.
func KnownStatus(s string) bool {
	for _, v := range Statuses {
		if v == s {
			return true
		}
	}
	return false
}

// Ops is the set of operations recorded by the event bus.
var Ops = []string{OpIngest, OpApply, OpDelta, OpVerify, OpDelete}

const (
	OpIngest = "ingest"
	OpApply  = "apply"
	OpDelta  = "delta"
	OpVerify = "verify"
	OpDelete = "delete"
)

// KnownOp reports whether op is a recognized operation.
func KnownOp(op string) bool {
	for _, v := range Ops {
		if v == op {
			return true
		}
	}
	return false
}
