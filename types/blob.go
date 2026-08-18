package types

// Blob is the manifest summary of a stored object. The full byte body is never
// materialized in SQLite; it is reconstructed on demand from the ordered chunk
// references whose content-addressed bytes live in the chunk directory.
type Blob struct {
	Name    string `json:"name"`
	Digest  string `json:"digest"`
	Chunks  int    `json:"chunks"`
	Bytes   int64  `json:"bytes"`
	Status  string `json:"status"`
	Created string `json:"created"`
	Updated string `json:"updated"`
}

// CloneBlob returns a value copy of b.
func CloneBlob(b Blob) Blob { return b }

// IsEmpty reports whether the blob carries no payload.
func (b Blob) IsEmpty() bool { return b.Chunks == 0 && b.Bytes == 0 }

// ShortDigest returns the first n hex characters of the strong digest.
func (b Blob) ShortDigest(n int) string {
	if n <= 0 || len(b.Digest) <= n {
		return b.Digest
	}
	return b.Digest[:n]
}
