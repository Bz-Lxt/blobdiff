package codec

import "encoding/binary"

// Frame wraps payload with a big-endian length prefix so a stream of variable
// messages can be decoded without a delimiter.
func Frame(payload []byte) []byte {
	out := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(out[:4], uint32(len(payload)))
	copy(out[4:], payload)
	return out
}

// Unframe extracts every complete frame from buf. The second return is the
// number of bytes consumed so a caller can advance its read cursor.
func Unframe(buf []byte) ([][]byte, int) {
	var out [][]byte
	i := 0
	for i+4 <= len(buf) {
		n := int(binary.BigEndian.Uint32(buf[i : i+4]))
		if n < 0 || i+4+n > len(buf) {
			return out, i
		}
		part := make([]byte, n)
		copy(part, buf[i+4:i+4+n])
		out = append(out, part)
		i += 4 + n
	}
	return out, i
}

// FrameSize returns how many bytes Frame would emit for a payload of n bytes.
func FrameSize(n int) int { return 4 + n }

// AppendFrame writes the framed form of payload into dst and returns the
// extended slice, the alloc-free variant used when packing many messages.
func AppendFrame(dst, payload []byte) []byte {
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(payload)))
	dst = append(dst, hdr[:]...)
	return append(dst, payload...)
}

// CountFrames returns how many complete frames buf contains.
func CountFrames(buf []byte) int {
	n := 0
	i := 0
	for i+4 <= len(buf) {
		l := int(binary.BigEndian.Uint32(buf[i : i+4]))
		if l < 0 || i+4+l > len(buf) {
			break
		}
		n++
		i += 4 + l
	}
	return n
}
