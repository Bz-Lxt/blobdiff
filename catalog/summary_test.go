package catalog

import (
	"testing"

	"github.com/Bz-Lxt/blobdiff/types"
)

func sampleBlobs() []types.Blob {
	return []types.Blob{
		{Name: "a", Bytes: 300, Chunks: 3, Status: StatusIngested, Digest: "da"},
		{Name: "b", Bytes: 100, Chunks: 1, Status: StatusVerified, Digest: "db"},
		{Name: "c", Bytes: 500, Chunks: 5, Status: StatusStale, Digest: "dc"},
		{Name: "d", Bytes: 200, Chunks: 2, Status: StatusIngested, Digest: "dd"},
	}
}

func chunkSets() func(types.Blob) map[string]bool {
	return func(b types.Blob) map[string]bool {
		switch b.Name {
		case "a":
			return map[string]bool{"s1": true, "s2": true, "s3": true}
		case "b":
			return map[string]bool{"s1": true}
		case "c":
			return map[string]bool{"s2": true, "s4": true, "s5": true, "s6": true, "s7": true}
		case "d":
			return map[string]bool{"s3": true, "s8": true}
		}
		return nil
	}
}

func TestSummarize(t *testing.T) {
	blobs := sampleBlobs()
	s := Summarize(blobs, func(b types.Blob) []types.Chunk {
		set := chunkSets()(b)
		out := make([]types.Chunk, 0, len(set))
		for k := range set {
			out = append(out, types.Chunk{Strong: k})
		}
		return out
	})
	if s.Blobs != 4 {
		t.Fatalf("Blobs = %d", s.Blobs)
	}
	if s.Bytes != 1100 {
		t.Fatalf("Bytes = %d", s.Bytes)
	}
	if s.Chunks != 11 {
		t.Fatalf("Chunks = %d", s.Chunks)
	}
	if s.Distinct != 8 {
		t.Fatalf("Distinct = %d, want 8", s.Distinct)
	}
	if s.ByStatus[StatusIngested] != 2 {
		t.Fatalf("ingested count = %d", s.ByStatus[StatusIngested])
	}
	if s.ByStatus[StatusStale] != 1 {
		t.Fatalf("stale count = %d", s.ByStatus[StatusStale])
	}
	if len(s.Top) == 0 || s.Top[0].Name != "c" {
		t.Fatalf("Top[0] = %+v, want c", s.Top[0])
	}
}

func TestTopByBytes(t *testing.T) {
	top := TopByBytes(sampleBlobs(), 2)
	if len(top) != 2 || top[0].Name != "c" || top[1].Name != "a" {
		t.Fatalf("TopByBytes = %+v", top)
	}
	if TopByBytes(nil, 3) != nil {
		t.Fatalf("nil TopByBytes")
	}
}

func TestTopByChunks(t *testing.T) {
	top := TopByChunks(sampleBlobs(), 2)
	if len(top) != 2 || top[0].Name != "c" {
		t.Fatalf("TopByChunks = %+v", top)
	}
}

func TestDedupRatio(t *testing.T) {
	r := DedupRatio(sampleBlobs(), chunkSets())
	// distinct 8, shared (s1,s2,s3) = 3 -> 3/8 = 0.375
	if r < 0.37 || r > 0.38 {
		t.Fatalf("DedupRatio = %v, want ~0.375", r)
	}
	if DedupRatio(nil, chunkSets()) != 0 {
		t.Fatalf("empty DedupRatio")
	}
}

func TestSelectByStatusAndStale(t *testing.T) {
	st := Stale(sampleBlobs())
	if len(st) != 1 || st[0].Name != "c" {
		t.Fatalf("Stale = %+v", st)
	}
	ing := SelectByStatus(sampleBlobs(), StatusIngested)
	if len(ing) != 2 {
		t.Fatalf("ingested = %d", len(ing))
	}
	if got := SelectByStatus(sampleBlobs(), "nope"); len(got) != 0 {
		t.Fatalf("unknown status should yield empty, got %+v", got)
	}
}

func TestCountByStatus(t *testing.T) {
	m := CountByStatus(sampleBlobs())
	if m[StatusIngested] != 2 || m[StatusVerified] != 1 || m[StatusStale] != 1 {
		t.Fatalf("CountByStatus = %+v", m)
	}
}

func TestNamesLookupTotals(t *testing.T) {
	blobs := sampleBlobs()
	names := Names(blobs)
	if len(names) != 4 || names[0] != "a" {
		t.Fatalf("Names = %+v", names)
	}
	b, ok := Lookup(blobs, "b")
	if !ok || b.Name != "b" {
		t.Fatalf("Lookup b = %+v %v", b, ok)
	}
	if _, ok := Lookup(blobs, "zzz"); ok {
		t.Fatalf("Lookup missing should fail")
	}
	if TotalBytes(blobs) != 1100 {
		t.Fatalf("TotalBytes = %d", TotalBytes(blobs))
	}
	if TotalChunks(blobs) != 11 {
		t.Fatalf("TotalChunks = %d", TotalChunks(blobs))
	}
}

func TestDescribeAndKind(t *testing.T) {
	if Describe(StatusIngested) != "已入库" {
		t.Fatalf("Describe ingested wrong")
	}
	if DescribeOp(OpIngest) != "入库" {
		t.Fatalf("DescribeOp ingest wrong")
	}
	if Color(StatusVerified) != "#22c55e" {
		t.Fatalf("Color verified wrong")
	}
	if Icon(StatusStale) != "⚠️" {
		t.Fatalf("Icon stale wrong")
	}
	if KnownStatus("ingested") != true || KnownStatus("nope") != false {
		t.Fatalf("KnownStatus wrong")
	}
	if KnownOp("apply") != true || KnownOp("nope") != false {
		t.Fatalf("KnownOp wrong")
	}
}
