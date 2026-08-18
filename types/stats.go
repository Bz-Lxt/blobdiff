package types

// Stats is the aggregate counters surfaced by the engine for the ops page and
// the /v1/stats endpoint.
type Stats struct {
	Blobs      int            `json:"blobs"`
	Chunks     int            `json:"chunks"`
	Bytes      int64          `json:"bytes"`
	DedupBytes int64          `json:"dedup_bytes"`
	Counters   map[string]int `json:"counters"`
}

// Apply merges a counter delta into stats; used when folding per-package
// snapshots together before rendering.
func (s *Stats) Apply(counters map[string]int) {
	if s.Counters == nil {
		s.Counters = map[string]int{}
	}
	for k, v := range counters {
		s.Counters[k] += v
	}
}

// Summary returns a one-line human description for the detail view.
func (s Stats) Summary() string {
	if s.Blobs == 0 {
		return "empty"
	}
	return "active"
}
