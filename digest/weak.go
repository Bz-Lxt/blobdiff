package digest

// Weak computes a non-rolling 32-bit fingerprint of body. It is used as a
// cheap pre-filter on full chunks: two blocks with different Weak values cannot
// be equal, so the engine skips the strong comparison in that case.
//
// The algorithm is a multiplicative hash over byte pairs that stays well below
// the cost of SHA-256 while still distributing distinct inputs.
func Weak(body []byte) uint32 {
	var h uint32 = 0x811C9DC5
	for i := 0; i < len(body); i++ {
		h ^= uint32(body[i])
		h *= 16777619
	}
	return h
}

// WeakString is the string convenience form of Weak.
func WeakString(s string) uint32 { return Weak([]byte(s)) }

// CombineWeak merges two weak fingerprints into one so a caller can fold a
// block-level weak into a segment-level weak without recomputing from bytes.
func CombineWeak(a, b uint32) uint32 {
	return (a * 16777619) ^ b
}

// Chain folds a previous digest into the next so that an ordered sequence of
// chunk addresses produces a position-sensitive body digest that changes when
// any block is inserted, removed or reordered.
func Chain(prev, next string) string {
	return SumString(prev + "|" + next)
}

// VerifyChain reports whether a non-empty chain of identifiers folds into a
// non-empty value. It is a sanity guard, not a security check.
func VerifyChain(ids []string) bool {
	if len(ids) == 0 {
		return true
	}
	acc := ids[0]
	for i := 1; i < len(ids); i++ {
		acc = Chain(acc, ids[i])
	}
	return acc != ""
}

// FoldChain returns the chained digest of ids in one pass.
func FoldChain(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	acc := ids[0]
	for i := 1; i < len(ids); i++ {
		acc = Chain(acc, ids[i])
	}
	return acc
}
