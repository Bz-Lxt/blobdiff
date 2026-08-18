package bufpool

import "io"

// CopyAll reads every byte from r into a pooled buffer, returning the buffer
// and any read error. The caller owns the returned buffer.
func CopyAll(r io.Reader, p *Pool) ([]byte, error) {
	buf := p.Get()
	tmp := make([]byte, 4096)
	for {
		n, err := r.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
		}
		if err == io.EOF {
			return buf, nil
		}
		if err != nil {
			return buf, err
		}
	}
}

// GrowAtLeast ensures buf has at least n bytes of capacity, reallocating into a
// pooled buffer when needed.
func GrowAtLeast(buf []byte, n int, p *Pool) []byte {
	if cap(buf) >= n {
		return buf[:n]
	}
	out := p.GetN(n)
	copy(out, buf)
	return out
}

// Trim returns buf truncated to n bytes, zeroing the tail for safety.
func Trim(buf []byte, n int) []byte {
	if n >= len(buf) {
		return buf
	}
	for i := n; i < len(buf); i++ {
		buf[i] = 0
	}
	return buf[:n]
}
