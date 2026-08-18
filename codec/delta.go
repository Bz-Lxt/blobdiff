package codec

// DeltaEncode replaces a sorted sequence with the differences between
// consecutive elements, which varint-encode much smaller.
func DeltaEncode(nums []uint64) []uint64 {
	if len(nums) == 0 {
		return nil
	}
	out := make([]uint64, len(nums))
	out[0] = nums[0]
	for i := 1; i < len(nums); i++ {
		if nums[i] >= nums[i-1] {
			out[i] = nums[i] - nums[i-1]
		} else {
			out[i] = nums[i]
		}
	}
	return out
}

// DeltaDecode inverts DeltaEncode by accumulating the differences.
func DeltaDecode(nums []uint64) []uint64 {
	if len(nums) == 0 {
		return nil
	}
	out := make([]uint64, len(nums))
	out[0] = nums[0]
	for i := 1; i < len(nums); i++ {
		out[i] = out[i-1] + nums[i]
	}
	return out
}

// ZigzagEncode maps a signed integer into an unsigned space so that small
// negative values still encode as short varints.
func ZigzagEncode(n int64) uint64 {
	return uint64(n<<1) ^ uint64(n>>63)
}

// ZigzagDecode inverts ZigzagEncode.
func ZigzagDecode(n uint64) int64 {
	return int64(n>>1) ^ -int64(n&1)
}

// EncodeOffsets packs a list of signed offsets as zigzagged delta varints.
func EncodeOffsets(offs []int64) []byte {
	if len(offs) == 0 {
		return nil
	}
	deltas := make([]uint64, len(offs))
	deltas[0] = ZigzagEncode(offs[0])
	for i := 1; i < len(offs); i++ {
		deltas[i] = ZigzagEncode(offs[i] - offs[i-1])
	}
	var out []byte
	for _, d := range deltas {
		out = append(out, PutUvarint(d)...)
	}
	return out
}

// DecodeOffsets inverts EncodeOffsets.
func DecodeOffsets(b []byte) []int64 {
	var out []int64
	var prev int64
	for len(b) > 0 {
		v, sz := Uvarint(b)
		if sz <= 0 {
			return out
		}
		prev += ZigzagDecode(v)
		out = append(out, prev)
		b = b[sz:]
	}
	return out
}
