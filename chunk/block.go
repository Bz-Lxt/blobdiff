package chunk

import "github.com/Bz-Lxt/blobdiff/digest"

// Sign describes one block's signatures computed from its bytes.
type Sign struct {
	Strong string
	Weak   uint32
	Size   int
}

// Sign computes the strong and weak signatures of a block.
func SignOf(block []byte) Sign {
	return Sign{Strong: digest.Sum(block), Weak: digest.Weak(block), Size: len(block)}
}

// SignAll computes signatures for a sequence of blocks in order.
func SignAll(blocks [][]byte) []Sign {
	out := make([]Sign, len(blocks))
	for i, b := range blocks {
		out[i] = SignOf(b)
	}
	return out
}

// StrongMatches reports whether block has the expected strong address.
func StrongMatches(block []byte, strong string) bool {
	return digest.Sum(block) == strong
}

// WeakMatches reports whether the cheap weak fingerprint of block equals want.
func WeakMatches(block []byte, want uint32) bool {
	return digest.Weak(block) == want
}

// Matches reports whether both weak and strong signatures agree, the two-stage
// check used during a delta pass.
func Matches(block []byte, s Sign) bool {
	return WeakMatches(block, s.Weak) && StrongMatches(block, s.Strong)
}
