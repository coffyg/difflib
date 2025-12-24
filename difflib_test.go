package difflib

import (
	"math"
	"strings"
	"testing"
)

// Helper to convert string to word slice
func words(s string) []string {
	if s == "" {
		return []string{}
	}
	return strings.Fields(s)
}

// Helper to convert string to char slice
func chars(s string) []string {
	result := make([]string, len(s))
	for i, c := range s {
		result[i] = string(c)
	}
	return result
}

func TestNewMatcher(t *testing.T) {
	a := words("hello world")
	b := words("hello there world")
	m := NewMatcher(a, b)

	if m == nil {
		t.Fatal("NewMatcher returned nil")
	}
	if len(m.a) != 2 {
		t.Errorf("expected len(a)=2, got %d", len(m.a))
	}
	if len(m.b) != 3 {
		t.Errorf("expected len(b)=3, got %d", len(m.b))
	}
}

func TestRatioIdentical(t *testing.T) {
	a := words("the quick brown fox")
	m := NewMatcher(a, a)
	ratio := m.Ratio()

	if ratio != 1.0 {
		t.Errorf("identical sequences should have ratio 1.0, got %f", ratio)
	}
}

func TestRatioCompletelyDifferent(t *testing.T) {
	a := words("abc def ghi")
	b := words("xyz uvw rst")
	m := NewMatcher(a, b)
	ratio := m.Ratio()

	if ratio != 0.0 {
		t.Errorf("completely different sequences should have ratio 0.0, got %f", ratio)
	}
}

func TestRatioPartialMatch(t *testing.T) {
	// "abcd" vs "bcde" - shares "bcd" (3 chars)
	// 2 * 3 / (4 + 4) = 6/8 = 0.75
	a := chars("abcd")
	b := chars("bcde")
	m := NewMatcher(a, b)
	ratio := m.Ratio()

	if math.Abs(ratio-0.75) > 0.001 {
		t.Errorf("expected ratio ~0.75, got %f", ratio)
	}
}

func TestRatioEmpty(t *testing.T) {
	// Both empty should be 1.0
	m := NewMatcher([]string{}, []string{})
	if m.Ratio() != 1.0 {
		t.Errorf("two empty sequences should have ratio 1.0, got %f", m.Ratio())
	}

	// One empty should be 0.0
	m = NewMatcher(words("hello"), []string{})
	if m.Ratio() != 0.0 {
		t.Errorf("one empty sequence should have ratio 0.0, got %f", m.Ratio())
	}
}

func TestGetMatchingBlocksSimple(t *testing.T) {
	// "abxcd" vs "abcd" - matches "ab" and "cd"
	a := chars("abxcd")
	b := chars("abcd")
	m := NewMatcher(a, b)
	blocks := m.GetMatchingBlocks()

	// Should have 3 blocks: (0,0,2), (3,2,2), sentinel (5,4,0)
	if len(blocks) != 3 {
		t.Fatalf("expected 3 blocks, got %d: %+v", len(blocks), blocks)
	}

	// First block: "ab"
	if blocks[0].A != 0 || blocks[0].B != 0 || blocks[0].Size != 2 {
		t.Errorf("first block should be (0,0,2), got %+v", blocks[0])
	}

	// Second block: "cd"
	if blocks[1].A != 3 || blocks[1].B != 2 || blocks[1].Size != 2 {
		t.Errorf("second block should be (3,2,2), got %+v", blocks[1])
	}

	// Sentinel
	if blocks[2].Size != 0 {
		t.Errorf("last block should be sentinel with size 0, got %+v", blocks[2])
	}
}

func TestGetMatchingBlocksSentinel(t *testing.T) {
	// Last block should always be (len(a), len(b), 0)
	a := words("hello world")
	b := words("hello there")
	m := NewMatcher(a, b)
	blocks := m.GetMatchingBlocks()

	last := blocks[len(blocks)-1]
	if last.A != len(a) || last.B != len(b) || last.Size != 0 {
		t.Errorf("sentinel should be (%d,%d,0), got %+v", len(a), len(b), last)
	}
}

func TestGetOpcodesSimple(t *testing.T) {
	// "qabxcd" vs "abycdf"
	a := chars("qabxcd")
	b := chars("abycdf")
	m := NewMatcher(a, b)
	ops := m.GetOpcodes()

	// Expected operations:
	// delete a[0:1] (q)
	// equal a[1:3] (ab) b[0:2] (ab)
	// replace a[3:4] (x) -> b[2:3] (y)
	// equal a[4:6] (cd) b[3:5] (cd)
	// insert b[5:6] (f)

	expected := []OpCode{
		{"delete", 0, 1, 0, 0},
		{"equal", 1, 3, 0, 2},
		{"replace", 3, 4, 2, 3},
		{"equal", 4, 6, 3, 5},
		{"insert", 6, 6, 5, 6},
	}

	if len(ops) != len(expected) {
		t.Fatalf("expected %d opcodes, got %d: %+v", len(expected), len(ops), ops)
	}

	for i, op := range ops {
		exp := expected[i]
		if op.Tag != exp.Tag || op.I1 != exp.I1 || op.I2 != exp.I2 || op.J1 != exp.J1 || op.J2 != exp.J2 {
			t.Errorf("opcode %d: expected %+v, got %+v", i, exp, op)
		}
	}
}

func TestFindLongestMatch(t *testing.T) {
	// " abcd" vs "abcd abcd" - longest match should be " abcd" starting at position 4 in b
	a := chars(" abcd")
	b := chars("abcd abcd")
	m := NewMatcher(a, b)

	match := m.FindLongestMatch(0, len(a), 0, len(b))

	// Should match " abcd" at b[4:9]
	if match.A != 0 || match.B != 4 || match.Size != 5 {
		t.Errorf("expected match (0,4,5), got %+v", match)
	}
}

func TestFindLongestMatchNoMatch(t *testing.T) {
	a := chars("ab")
	b := chars("c")
	m := NewMatcher(a, b)

	match := m.FindLongestMatch(0, len(a), 0, len(b))

	if match.Size != 0 {
		t.Errorf("expected no match (size 0), got %+v", match)
	}
}

func TestQuickRatio(t *testing.T) {
	a := chars("abcd")
	b := chars("bcde")
	m := NewMatcher(a, b)

	quick := m.QuickRatio()
	real := m.Ratio()

	// QuickRatio should be >= Ratio (it's an upper bound)
	if quick < real {
		t.Errorf("QuickRatio (%f) should be >= Ratio (%f)", quick, real)
	}
}

func TestRealQuickRatio(t *testing.T) {
	a := chars("abcd")
	b := chars("bcde")
	m := NewMatcher(a, b)

	realQuick := m.RealQuickRatio()
	quick := m.QuickRatio()

	// RealQuickRatio should be >= QuickRatio (it's an even looser upper bound)
	if realQuick < quick {
		t.Errorf("RealQuickRatio (%f) should be >= QuickRatio (%f)", realQuick, quick)
	}
}

func TestSetSeq1(t *testing.T) {
	a := words("hello world")
	b := words("hello there")
	m := NewMatcher(a, b)

	ratio1 := m.Ratio()

	// Change a to be identical to b
	m.SetSeq1(b)
	ratio2 := m.Ratio()

	if ratio2 != 1.0 {
		t.Errorf("after SetSeq1 to match b, ratio should be 1.0, got %f", ratio2)
	}
	if ratio1 == ratio2 {
		t.Error("ratios should differ after SetSeq1")
	}
}

func TestSetSeq2(t *testing.T) {
	a := words("hello world")
	b := words("hello there")
	m := NewMatcher(a, b)

	ratio1 := m.Ratio()

	// Change b to be identical to a
	m.SetSeq2(a)
	ratio2 := m.Ratio()

	if ratio2 != 1.0 {
		t.Errorf("after SetSeq2 to match a, ratio should be 1.0, got %f", ratio2)
	}
	if ratio1 == ratio2 {
		t.Error("ratios should differ after SetSeq2")
	}
}

func TestMatchingBlocksMonotonic(t *testing.T) {
	// Matching blocks should be monotonically increasing in both A and B
	a := words("the quick brown fox jumps over the lazy dog")
	b := words("the lazy brown fox leaps over the quick cat")
	m := NewMatcher(a, b)
	blocks := m.GetMatchingBlocks()

	for i := 1; i < len(blocks)-1; i++ { // Exclude sentinel
		if blocks[i].A < blocks[i-1].A+blocks[i-1].Size {
			t.Errorf("block %d A not monotonic: %+v vs previous %+v", i, blocks[i], blocks[i-1])
		}
		if blocks[i].B < blocks[i-1].B+blocks[i-1].Size {
			t.Errorf("block %d B not monotonic: %+v vs previous %+v", i, blocks[i], blocks[i-1])
		}
	}
}

func TestWithJunk(t *testing.T) {
	// Test that junk elements are handled correctly
	a := chars("private Thread currentThread;")
	b := chars("private volatile Thread currentThread;")

	// Without junk - spaces are normal elements
	m1 := NewMatcher(a, b)
	ratio1 := m1.Ratio()

	// With spaces as junk
	isJunk := func(s string) bool { return s == " " }
	m2 := NewMatcherWithJunk(a, b, isJunk)
	ratio2 := m2.Ratio()

	// Both should be similar but might differ slightly
	if ratio1 < 0.5 || ratio2 < 0.5 {
		t.Errorf("both ratios should be high, got %f and %f", ratio1, ratio2)
	}
}

func TestAutoJunk(t *testing.T) {
	// Create a sequence with a very common element
	a := make([]string, 300)
	b := make([]string, 300)
	for i := 0; i < 300; i++ {
		a[i] = "common"
		b[i] = "common"
	}
	// Add some unique elements
	a[0] = "unique_a"
	b[299] = "unique_b"

	m := NewMatcher(a, b)

	// With autojunk enabled (default), "common" should be treated as junk
	// because it appears in >1% of elements (>3 times)
	if !m.bPopular["common"] {
		t.Error("'common' should be marked as popular with autojunk enabled")
	}

	// Disable autojunk
	m.SetAutoJunk(false)
	if m.bPopular["common"] {
		t.Error("'common' should not be marked as popular with autojunk disabled")
	}
}

func TestGetCloseMatches(t *testing.T) {
	// Use character-level comparison for this test (like Python's example)
	word := chars("appel")
	possibilities := [][]string{
		chars("ape"),
		chars("apple"),
		chars("peach"),
		chars("puppy"),
	}

	matches := GetCloseMatches(word, possibilities, 3, 0.6)

	if len(matches) == 0 {
		t.Fatal("expected at least one match")
	}

	// "apple" should be the closest match (chars: a,p,p,l,e)
	found := false
	for _, match := range matches {
		if strings.Join(match, "") == "apple" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected 'apple' to be in close matches, got %v", matches)
	}
}

func TestGetCloseMatchesNoMatches(t *testing.T) {
	word := words("xyz")
	possibilities := [][]string{
		words("abc"),
		words("def"),
	}

	matches := GetCloseMatches(word, possibilities, 3, 0.6)

	if len(matches) != 0 {
		t.Errorf("expected no matches, got %d", len(matches))
	}
}

// Benchmark tests
func BenchmarkRatio(b *testing.B) {
	a := words("the quick brown fox jumps over the lazy dog")
	seq := words("the lazy brown fox leaps over the quick cat")
	m := NewMatcher(a, seq)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.Ratio()
	}
}

func BenchmarkGetMatchingBlocks(b *testing.B) {
	a := words("the quick brown fox jumps over the lazy dog and runs away")
	seq := words("the lazy brown fox leaps over the quick cat and stays")
	m := NewMatcher(a, seq)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.matchingBlocks = nil // Force recomputation
		m.GetMatchingBlocks()
	}
}

func BenchmarkLongSequences(b *testing.B) {
	// Generate two somewhat similar sequences
	base := make([]string, 1000)
	for i := range base {
		base[i] = string(rune('a' + (i % 26)))
	}
	a := make([]string, 1000)
	copy(a, base)
	seq := make([]string, 1000)
	copy(seq, base)
	// Modify some elements
	for i := 0; i < 100; i++ {
		seq[i*10] = "X"
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := NewMatcher(a, seq)
		m.Ratio()
	}
}

// Test edge cases
func TestSingleElement(t *testing.T) {
	a := []string{"hello"}
	b := []string{"hello"}
	m := NewMatcher(a, b)

	if m.Ratio() != 1.0 {
		t.Errorf("single identical element should have ratio 1.0, got %f", m.Ratio())
	}

	blocks := m.GetMatchingBlocks()
	if len(blocks) != 2 { // One match + sentinel
		t.Errorf("expected 2 blocks, got %d", len(blocks))
	}
}

func TestDuplicateElements(t *testing.T) {
	a := words("the the the")
	b := words("the the")
	m := NewMatcher(a, b)

	ratio := m.Ratio()
	// 2 matches * 2 / (3 + 2) = 4/5 = 0.8
	if math.Abs(ratio-0.8) > 0.001 {
		t.Errorf("expected ratio ~0.8, got %f", ratio)
	}
}

func TestOpcodesCaching(t *testing.T) {
	a := chars("abc")
	b := chars("def")
	m := NewMatcher(a, b)

	ops1 := m.GetOpcodes()
	ops2 := m.GetOpcodes()

	// Should return same slice (cached)
	if &ops1[0] != &ops2[0] {
		t.Error("GetOpcodes should return cached result")
	}
}

func TestMatchingBlocksCaching(t *testing.T) {
	a := chars("abc")
	b := chars("abc")
	m := NewMatcher(a, b)

	blocks1 := m.GetMatchingBlocks()
	blocks2 := m.GetMatchingBlocks()

	// Should return same slice (cached)
	if &blocks1[0] != &blocks2[0] {
		t.Error("GetMatchingBlocks should return cached result")
	}
}

// Test the example from Python docs
func TestPythonDocExample(t *testing.T) {
	a := chars("private Thread currentThread;")
	b := chars("private volatile Thread currentThread;")

	m := NewMatcherWithJunk(a, b, func(s string) bool { return s == " " })
	ratio := m.Ratio()

	// Python example gives ~0.87
	if ratio < 0.85 || ratio > 0.90 {
		t.Errorf("expected ratio around 0.87, got %f", ratio)
	}
}

// =====================================================
// Tests for string convenience functions
// =====================================================

func TestStringRatio(t *testing.T) {
	// Identical strings
	ratio := StringRatio("hello world", "hello world")
	if ratio != 1.0 {
		t.Errorf("identical strings should have ratio 1.0, got %f", ratio)
	}

	// Different strings
	ratio = StringRatio("hello world", "goodbye moon")
	if ratio != 0.0 {
		t.Errorf("completely different strings should have ratio 0.0, got %f", ratio)
	}

	// Partial match
	ratio = StringRatio("the quick brown fox", "the lazy brown dog")
	if ratio < 0.3 || ratio > 0.7 {
		t.Errorf("partial match should have intermediate ratio, got %f", ratio)
	}
}

func TestCharRatio(t *testing.T) {
	// Identical strings
	ratio := CharRatio("hello", "hello")
	if ratio != 1.0 {
		t.Errorf("identical strings should have ratio 1.0, got %f", ratio)
	}

	// Similar strings (appel vs apple)
	ratio = CharRatio("appel", "apple")
	if ratio < 0.7 {
		t.Errorf("appel vs apple should have high ratio, got %f", ratio)
	}
}

func TestFindBestMatch(t *testing.T) {
	haystack := "The quick brown fox jumps over the lazy dog and runs away"
	needle := "brown fox jumps"

	start, end, ratio := FindBestMatch(needle, haystack)

	if ratio < 0.9 {
		t.Errorf("expected high ratio for exact substring match, got %f", ratio)
	}

	// Check that the match is in the right area
	haystackWords := strings.Fields(haystack)
	matched := strings.Join(haystackWords[start:end], " ")
	if !strings.Contains(matched, "brown") || !strings.Contains(matched, "fox") {
		t.Errorf("match should contain 'brown fox', got '%s'", matched)
	}
}

func TestFindBestMatchFuzzy(t *testing.T) {
	haystack := "The quick brown fox jumps over the lazy dog"
	needle := "quick brown fox" // Shares common words

	start, end, ratio := FindBestMatch(needle, haystack)

	if ratio < 0.8 {
		t.Errorf("expected high ratio for matching words, got %f", ratio)
	}

	haystackWords := strings.Fields(haystack)
	if start >= end || end > len(haystackWords) {
		t.Errorf("invalid indices: start=%d, end=%d, len=%d", start, end, len(haystackWords))
	}

	// Verify the match location
	matched := strings.Join(haystackWords[start:end], " ")
	if !strings.Contains(matched, "brown") {
		t.Errorf("match should contain 'brown', got '%s'", matched)
	}
}

func TestFindBestMatchNoMatch(t *testing.T) {
	haystack := "The quick brown fox"
	needle := "xyz abc def"

	_, _, ratio := FindBestMatch(needle, haystack)

	if ratio > 0.3 {
		t.Errorf("expected low ratio for no match, got %f", ratio)
	}
}

func TestFindBestMatchEmpty(t *testing.T) {
	start, end, ratio := FindBestMatch("", "some text")
	if start != 0 || end != 0 || ratio != 0 {
		t.Errorf("empty needle should return zeros, got %d, %d, %f", start, end, ratio)
	}

	start, end, ratio = FindBestMatch("some text", "")
	if start != 0 || end != 0 || ratio != 0 {
		t.Errorf("empty haystack should return zeros, got %d, %d, %f", start, end, ratio)
	}
}

func TestHasMinOverlap(t *testing.T) {
	a := words("hello world foo bar")
	b := words("hello world baz qux")

	// 50% overlap (hello, world)
	if !hasMinOverlap(a, b, 0.5) {
		t.Error("should have at least 50% overlap")
	}

	// 75% overlap required - should fail
	if hasMinOverlap(a, b, 0.75) {
		t.Error("should not have 75% overlap")
	}
}

// Benchmark for string functions
func BenchmarkStringRatio(b *testing.B) {
	s1 := "the quick brown fox jumps over the lazy dog"
	s2 := "the lazy brown fox leaps over the quick cat"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		StringRatio(s1, s2)
	}
}

func BenchmarkFindBestMatch(b *testing.B) {
	haystack := "The quick brown fox jumps over the lazy dog and runs away into the forest where it finds a cozy den"
	needle := "fox jumps over"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		FindBestMatch(needle, haystack)
	}
}
