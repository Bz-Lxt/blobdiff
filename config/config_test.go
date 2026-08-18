package config

import "testing"

func TestNormalizeDefaults(t *testing.T) {
	c, err := Normalize(Config{})
	if err != nil {
		t.Fatal(err)
	}
	if c.Dir != "data" || c.Addr != ":8080" || c.ChunkSize != 2048 || c.Quota != 4096 || c.Port != 18107 {
		t.Fatalf("defaults %+v", c)
	}
}

func TestNormalizeBadAddr(t *testing.T) {
	if _, err := Normalize(Config{Addr: "noport"}); err == nil {
		t.Fatal("expected error for addr without port")
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("BLOBDIFF_DIR", "/tmp/x")
	t.Setenv("BLOBDIFF_ADDR", ":9999")
	t.Setenv("BLOBDIFF_CHUNK", "512")
	t.Setenv("BLOBDIFF_PORT", "18107")
	c := FromEnv(Config{})
	if c.Dir != "/tmp/x" || c.Addr != ":9999" || c.ChunkSize != 512 || c.Port != 18107 {
		t.Fatalf("env %+v", c)
	}
}

func TestValidName(t *testing.T) {
	if !ValidName("hello") {
		t.Fatal("valid name")
	}
	if ValidName("") {
		t.Fatal("empty name")
	}
	if ValidName("a/b") {
		t.Fatal("path separator in name")
	}
}

func TestChunkBounds(t *testing.T) {
	if n, ok := ChunkBounds(10); n != 64 || ok {
		t.Fatalf("lower clamp %d %v", n, ok)
	}
	if n, ok := ChunkBounds(1 << 22); n != 1<<20 || ok {
		t.Fatalf("upper clamp %d %v", n, ok)
	}
}

func TestJoinPath(t *testing.T) {
	if got := JoinPath("a", "b", "c"); got != "a/b/c" {
		t.Fatalf("join %s", got)
	}
	if got := JoinPath("/a/", "/b/"); got != "a/b" {
		t.Fatalf("join trim %s", got)
	}
}
