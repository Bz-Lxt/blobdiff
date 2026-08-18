package wal

// FilterOp returns the subset of recs whose Op matches op.
func FilterOp(recs []Record, op string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Op == op {
			out = append(out, rec)
		}
	}
	return out
}

// LastSeq returns the highest sequence number among recs, or zero if empty.
func LastSeq(recs []Record) uint64 {
	var n uint64
	for _, rec := range recs {
		if rec.Seq > n {
			n = rec.Seq
		}
	}
	return n
}

// Since returns records whose sequence is strictly greater than from.
func Since(recs []Record, from uint64) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Seq > from {
			out = append(out, rec)
		}
	}
	return out
}

// UpTo returns records whose sequence is at most to.
func UpTo(recs []Record, to uint64) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Seq <= to {
			out = append(out, rec)
		}
	}
	return out
}

// CountOp returns how many records carry op.
func CountOp(recs []Record, op string) int {
	n := 0
	for _, rec := range recs {
		if rec.Op == op {
			n++
		}
	}
	return n
}

// StampOf returns the stamp of the last record matching op, or the empty string.
func StampOf(recs []Record, op string) string {
	for i := len(recs) - 1; i >= 0; i-- {
		if recs[i].Op == op {
			return recs[i].Stamp
		}
	}
	return ""
}
