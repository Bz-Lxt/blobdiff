package idgen

import "testing"

func TestIsHexAndNormalize(t *testing.T) {
	if !IsHex("0123456789abcdef") {
		t.Fatalf("valid hex rejected")
	}
	if IsHex("0123456789ABCDEF") {
		t.Fatalf("uppercase should be rejected as non-lowercase-hex")
	}
	if IsHex("") {
		t.Fatalf("empty IsHex")
	}
	if got := NormalizeID("  ABC123  "); got != "abc123" {
		t.Fatalf("NormalizeID = %q", got)
	}
	if !ValidateID("aabbcc") {
		t.Fatalf("valid id rejected")
	}
	if ValidateID("aab") {
		t.Fatalf("odd-length id should be invalid")
	}
	if ValidateID("aabbGG") {
		t.Fatalf("non-hex should be invalid")
	}
}

func TestPrefixSuffix(t *testing.T) {
	if got := Prefix("abcdef"); got != "ab" {
		t.Fatalf("Prefix = %q", got)
	}
	if got := Prefix("a"); got != "x0" {
		t.Fatalf("Prefix short = %q", got)
	}
	if got := Suffix("abcdef", 3); got != "def" {
		t.Fatalf("Suffix = %q", got)
	}
	if got := Suffix("ab", 8); got != "ab" {
		t.Fatalf("Suffix longer than id = %q", got)
	}
}

func TestDistanceAndCommonPrefix(t *testing.T) {
	if got := Distance("abcdef", "abcdez"); got != 1 {
		t.Fatalf("Distance = %d", got)
	}
	if got := Distance("ab", "abcdef"); got != 4 {
		t.Fatalf("Distance length diff = %d", got)
	}
	if got := CommonPrefix("abcdef", "abcxyz"); got != 3 {
		t.Fatalf("CommonPrefix = %d", got)
	}
}

func TestFilterDedupPartition(t *testing.T) {
	ids := []string{"aabb", "AABB", "ccdd", "zz", "aabb"}
	v := FilterValid(ids)
	if len(v) != 4 { // aabb, aabb(norm), ccdd, aabb — zz is not hex
		t.Fatalf("FilterValid = %+v", v)
	}
	d := Dedup(ids)
	if len(d) != 3 || d[0] != "aabb" || d[1] != "ccdd" {
		t.Fatalf("Dedup = %+v", d)
	}
	if !Contains(ids, "aabb") {
		t.Fatalf("Contains should be true")
	}
	if Contains(ids, "nope") {
		t.Fatalf("Contains missing should be false")
	}
	if Index(ids, "ccdd") != 2 {
		t.Fatalf("Index = %d", Index(ids, "ccdd"))
	}
	valid, invalid := Partition(ids)
	if len(valid) != 4 || len(invalid) != 1 {
		t.Fatalf("Partition = %+v / %+v", valid, invalid)
	}
}

func TestJoinWithAndFoldSet(t *testing.T) {
	if got := JoinWith([]string{"a", " ", "b", ""}, ","); got != "a,b" {
		t.Fatalf("JoinWith = %q", got)
	}
	fs := FoldSet([]string{"aabb", "ccdd", "aabb"})
	if len(fs) != 2 {
		t.Fatalf("FoldSet = %+v", fs)
	}
}

func TestManyDistinctCount(t *testing.T) {
	ids := Many("p", 5)
	if len(ids) != 5 {
		t.Fatalf("Many = %d", len(ids))
	}
	if !Distinct(ids) {
		t.Fatalf("Many ids not distinct")
	}
	if Distinct([]string{"a", "a"}) {
		t.Fatalf("Distinct should be false for dup")
	}
	if Count([]string{"", "a", "b"}) != 2 {
		t.Fatalf("Count = %d", Count([]string{"", "a", "b"}))
	}
	if Many("p", 0) != nil {
		t.Fatalf("Many(0) should be nil")
	}
}

func TestNextAndNamed(t *testing.T) {
	a := Next("p", nil)
	b := Next("p", nil)
	if a == "" || a == b {
		t.Fatalf("Next should produce unique non-empty ids: %q %q", a, b)
	}
	if !ValidateID(a) {
		t.Fatalf("Next id not valid hex: %q", a)
	}
	n := Named("p", "label", nil)
	if !ValidateID(n) {
		t.Fatalf("Named id not valid: %q", n)
	}
	if Stamp(nil) == "" {
		t.Fatalf("Stamp should be non-empty")
	}
	if Short6(a) == "" {
		t.Fatalf("Short6 empty")
	}
	if Prefixed("pre", "id") != "pre:id" {
		t.Fatalf("Prefixed = %q", Prefixed("pre", "id"))
	}
	if Prefixed("", "id") != "id" {
		t.Fatalf("Prefixed empty prefix = %q", Prefixed("", "id"))
	}
}
