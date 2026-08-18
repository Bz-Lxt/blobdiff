package textutil

import (
	"strings"
	"testing"
)

func TestHumanBytes(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{0, "0B"},
		{500, "500B"},
		{2048, "2.00KB"},
		{1 << 20, "1.00MB"},
		{1 << 30, "1.00GB"},
		{1 << 40, "1.00TB"},
	}
	for _, c := range cases {
		if got := HumanBytes(c.n); got != c.want {
			t.Fatalf("HumanBytes(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

func TestCountWordAndPercent(t *testing.T) {
	if got := CountWord(1, "blob", "blobs"); got != "1 blob" {
		t.Fatalf("CountWord singular = %q", got)
	}
	if got := CountWord(3, "blob", "blobs"); got != "3 blobs" {
		t.Fatalf("CountWord plural = %q", got)
	}
	if got := Percent(1, 4); got != "25%" {
		t.Fatalf("Percent = %q", got)
	}
	if got := Percent(1, 0); got != "0%" {
		t.Fatalf("Percent zero denom = %q", got)
	}
	if got := Ratiod(1, 8); got != "12.5%" {
		t.Fatalf("Ratiod = %q", got)
	}
}

func TestBar(t *testing.T) {
	if got := Bar(0.5, 10); got != "#####"+"-----" {
		t.Fatalf("Bar(0.5,10) = %q", got)
	}
	if got := Bar(2, 10); got != "##########" {
		t.Fatalf("Bar clamp high = %q", got)
	}
	if got := Bar(-1, 10); got != "----------" {
		t.Fatalf("Bar clamp low = %q", got)
	}
	if Bar(0.5, 0) != "" {
		t.Fatalf("Bar(0.5,0) should be empty")
	}
}

func TestTable(t *testing.T) {
	rows := [][]string{
		{"name", "size"},
		{"a", "10"},
		{"longname", "200"},
	}
	out := Table(rows, 8)
	lines := strings.Split(out, "\n")
	if len(lines) != 3 {
		t.Fatalf("Table lines = %d", len(lines))
	}
	if !strings.HasPrefix(lines[0], "name") {
		t.Fatalf("header wrong: %q", lines[0])
	}
	// cells should be column-aligned by padding to longest
	if !strings.Contains(lines[2], "longname") {
		t.Fatalf("last row wrong: %q", lines[2])
	}
	if Table(nil, 8) != "" {
		t.Fatalf("nil Table should be empty")
	}
}

func TestTrimLines(t *testing.T) {
	in := "\n\nhello\n\n\nworld\n\n"
	out := TrimLines(in)
	if out != "hello\n\nworld" {
		t.Fatalf("TrimLines = %q", out)
	}
	if TrimLines("   \n\n   ") != "" {
		t.Fatalf("all-blank TrimLines should be empty")
	}
}

func TestEllipsizeMiddle(t *testing.T) {
	s := strings.Repeat("a", 40)
	got := EllipsizeMiddle(s, 4, 4)
	runes := []rune(got)
	if len(runes) != 9 || string(runes[:4]) != "aaaa" || string(runes[len(runes)-4:]) != "aaaa" {
		t.Fatalf("EllipsizeMiddle = %q (runes=%d)", got, len(runes))
	}
	if got := EllipsizeMiddle("short", 4, 4); got != "short" {
		t.Fatalf("EllipsizeMiddle short = %q", got)
	}
}

func TestJoinNonEmpty(t *testing.T) {
	if got := JoinNonEmpty([]string{"a", " ", "b", ""}, ","); got != "a,b" {
		t.Fatalf("JoinNonEmpty = %q", got)
	}
}

func TestSingularize(t *testing.T) {
	if got := Singularize("blobs", 1); got != "blob" {
		t.Fatalf("Singularize(1) = %q", got)
	}
	if got := Singularize("blobs", 3); got != "blobs" {
		t.Fatalf("Singularize(3) = %q", got)
	}
}

func TestExistingTextutil(t *testing.T) {
	if got := Clip("  hello world  ", 5); got != "hello" {
		t.Fatalf("Clip = %q", got)
	}
	if !NonEmpty(" x ") {
		t.Fatalf("NonEmpty")
	}
	if got := SplitCSV("a, b , ,c"); len(got) != 3 || got[1] != "b" {
		t.Fatalf("SplitCSV = %+v", got)
	}
	if got := JoinCSV([]string{"a", " b ", ""}); got != "a,b" {
		t.Fatalf("JoinCSV = %q", got)
	}
	if got := NormalizeName("  My Blob Name  "); got != "my-blob-name" {
		t.Fatalf("NormalizeName = %q", got)
	}
	if got := Quote(`say "hi"`); got != `"say \"hi\""` {
		t.Fatalf("Quote = %q", got)
	}
	if got := PadLeft("5", '0', 4); got != "0005" {
		t.Fatalf("PadLeft = %q", got)
	}
	if got := Pad("ab", ' ', 5); got != "ab   " {
		t.Fatalf("Pad = %q", got)
	}
	if got := Center("ab", 6); got != "  ab  " {
		t.Fatalf("Center = %q", got)
	}
	if got := Truncate("abcdef", 5); got != "ab..." {
		t.Fatalf("Truncate = %q", got)
	}
	if got := SnakeCase("HelloWorld foo-bar"); got != "hello_world_foo_bar" {
		t.Fatalf("SnakeCase = %q", got)
	}
	if got := FirstLine("a\nb"); got != "a" {
		t.Fatalf("FirstLine = %q", got)
	}
	parts := Chunk([]byte("abcdef"), 2)
	if len(parts) != 3 || string(parts[1]) != "cd" {
		t.Fatalf("Chunk = %+v", parts)
	}
	if got := Concat([][]byte{[]byte("ab"), []byte("cd")}); string(got) != "abcd" {
		t.Fatalf("Concat = %q", got)
	}
	if got := SliceView([]byte("abcdef"), 1, 4); string(got) != "bcd" {
		t.Fatalf("SliceView = %q", got)
	}
	if !EqualBytes([]byte("ab"), []byte("ab")) {
		t.Fatalf("EqualBytes true")
	}
	if EqualBytes([]byte("ab"), []byte("ac")) {
		t.Fatalf("EqualBytes false")
	}
}
