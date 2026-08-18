package digest

import "testing"

func TestSumHex(t *testing.T) {
	got := Sum([]byte("hello"))
	if got != "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824" {
		t.Fatalf("unexpected sum %s", got)
	}
	if Encode(nil) != "" {
		t.Fatal("empty encode")
	}
}

func TestWeakDeterministic(t *testing.T) {
	a := Weak([]byte("abc"))
	b := Weak([]byte("abc"))
	if a != b {
		t.Fatalf("weak not deterministic %d %d", a, b)
	}
	if Weak([]byte("abd")) == a {
		t.Fatal("weak collided")
	}
}

func TestCRC32(t *testing.T) {
	if CRC32([]byte("123456789")) != 0xCBF43926 {
		t.Fatalf("crc32 mismatch %x", CRC32([]byte("123456789")))
	}
}

func TestChainOrderSensitive(t *testing.T) {
	a := FoldChain([]string{"x", "y"})
	b := FoldChain([]string{"y", "x"})
	if a == b {
		t.Fatal("chain should be order sensitive")
	}
	if !VerifyChain([]string{"a", "b", "c"}) {
		t.Fatal("verify chain")
	}
}

func TestHexHelpers(t *testing.T) {
	if !IsValid("deadbeef", 8) {
		t.Fatal("valid hex")
	}
	if IsValid("zz", 2) {
		t.Fatal("invalid hex accepted")
	}
	if Short("abcdef", 3) != "abc" {
		t.Fatal("short")
	}
	if PadRight("ab", 4) != "ab00" {
		t.Fatal("padright")
	}
	if !EqualFold("  ABC  ", "abc") {
		t.Fatal("equalfold")
	}
	b, err := Decode("DEADBEEF")
	if err != nil || len(b) != 4 {
		t.Fatalf("decode %v %v", b, err)
	}
}

func TestNormalizeID(t *testing.T) {
	if NormalizeID("  AB-12-CD  ") != "ab12cd" {
		t.Fatalf("normalize %s", NormalizeID("  AB-12-CD  "))
	}
	if PadHex("ab", 6) != "0000ab" {
		t.Fatal("padhex")
	}
	if len(SplitChunks("aabbccddee", 2)) != 5 {
		t.Fatal("splitchunks")
	}
	if JoinChunks([]string{"aa", "bb"}, "-") != "aa-bb" {
		t.Fatal("joinchunks")
	}
}
