package segment

import "github.com/Bz-Lxt/blobdiff/digest"

// Checksum returns the CRC32 of body, a secondary integrity tag written
// alongside chunk bytes so that a torn write can be detected on read.
func Checksum(body []byte) uint32 { return digest.CRC32(body) }

// Intact reports whether body still matches a previously recorded checksum.
func Intact(body []byte, want uint32) bool { return Checksum(body) == want }

// Tagged bundles a body with its computed checksum.
type Tagged struct {
	Body []byte
	CRC  uint32
}

// Tag computes the checksum of body and returns a Tagged value.
func Tag(body []byte) Tagged { return Tagged{Body: body, CRC: Checksum(body)} }

// Verify returns true when the bundled checksum still matches the body.
func (t Tagged) Verify() bool { return Intact(t.Body, t.CRC) }
