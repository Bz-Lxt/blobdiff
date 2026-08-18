package segment

import (
	"path/filepath"
	"testing"
)

func TestWriteReadExists(t *testing.T) {
	dir := t.TempDir()
	body := []byte("hello chunk")
	if err := Write(dir, "abc", body); err != nil {
		t.Fatal(err)
	}
	if !Exists(dir, "abc") {
		t.Fatal("exists")
	}
	got, err := Read(dir, "abc")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hello chunk" {
		t.Fatalf("read %s", got)
	}
	sz, _ := Size(dir, "abc")
	if sz != int64(len(body)) {
		t.Fatalf("size %d", sz)
	}
}

func TestRemove(t *testing.T) {
	dir := t.TempDir()
	_ = Write(dir, "x", []byte("x"))
	if err := Remove(dir, "x"); err != nil {
		t.Fatal(err)
	}
	if Exists(dir, "x") {
		t.Fatal("still exists")
	}
	if err := Remove(dir, "missing"); err != nil {
		t.Fatal("remove missing should be nil")
	}
}

func TestListCount(t *testing.T) {
	dir := t.TempDir()
	_ = Write(dir, "a", []byte("aa"))
	_ = Write(dir, "b", []byte("bbb"))
	names, _ := List(dir)
	if len(names) != 2 {
		t.Fatalf("list %d", len(names))
	}
	n, _ := Count(dir)
	if n != 2 {
		t.Fatalf("count %d", n)
	}
	total, _ := TotalBytes(dir)
	if total != 5 {
		t.Fatalf("total %d", total)
	}
}

func TestNameShard(t *testing.T) {
	if Name("abcdef") != "ab/abcdef" {
		t.Fatalf("name %s", Name("abcdef"))
	}
	if ShardDir("abcdef") != "ab" {
		t.Fatal("sharddir")
	}
	if Name("a") != "x0/a" {
		t.Fatalf("short name %s", Name("a"))
	}
}

func TestHumanSize(t *testing.T) {
	if HumanSize(1024) != "1.00KB" {
		t.Fatalf("human %s", HumanSize(1024))
	}
	if ShouldRotate(2048, 1024) != true {
		t.Fatal("rotate")
	}
}

func TestChecksumIntact(t *testing.T) {
	body := []byte("integrity check")
	c := Checksum(body)
	if !Intact(body, c) {
		t.Fatal("intact")
	}
	if Intact(body, c+1) {
		t.Fatal("intact false positive")
	}
	tagged := Tag(body)
	if !tagged.Verify() {
		t.Fatal("tag verify")
	}
	_ = filepath.Join
}
