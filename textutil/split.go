package textutil

// Chunk divides body into fixed-size pieces, allocating a copy of each.
func Chunk(body []byte, size int) [][]byte {
	if size <= 0 {
		size = 4096
	}
	if len(body) == 0 {
		return nil
	}
	out := make([][]byte, 0, (len(body)+size-1)/size)
	for i := 0; i < len(body); i += size {
		j := i + size
		if j > len(body) {
			j = len(body)
		}
		part := make([]byte, j-i)
		copy(part, body[i:j])
		out = append(out, part)
	}
	return out
}

// Concat joins parts into a single buffer.
func Concat(parts [][]byte) []byte {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	out := make([]byte, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// SliceView returns a view of body between [from, to) without copying.
func SliceView(body []byte, from, to int) []byte {
	if from < 0 {
		from = 0
	}
	if to > len(body) {
		to = len(body)
	}
	if from >= to {
		return nil
	}
	return body[from:to]
}

// EqualBytes reports whether two byte slices are equal.
func EqualBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
