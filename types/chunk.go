package types

// Chunk is one content-addressed block of a blob. Strong is the SHA-256 hex of
// the block bytes and also the on-disk file name under the chunk directory.
// Weak is a cheap rolling checksum used to locate candidate matches during a
// delta pass before paying for a full strong comparison.
type Chunk struct {
	Ord    int    `json:"ord"`
	Strong string `json:"strong"`
	Weak   uint32 `json:"weak"`
	Size   int    `json:"size"`
}

// EqualStrong reports whether two chunks share the same content address.
func (c Chunk) EqualStrong(o Chunk) bool { return c.Strong == o.Strong && c.Strong != "" }

// IsLiteral reports whether the chunk has no content address yet, i.e. it still
// carries inline bytes that have not been deduplicated.
func (c Chunk) IsLiteral() bool { return c.Strong == "" }

// Key returns the stable sort key for a chunk within a manifest.
func (c Chunk) Key() string {
	if c.Strong == "" {
		return ""
	}
	return c.Strong
}
