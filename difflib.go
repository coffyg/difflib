// Package difflib provides sequence matching and comparison utilities.
//
// The main type is SequenceMatcher, which finds the longest contiguous
// matching subsequences between two sequences. This is useful for:
//   - Text alignment (finding where extracted text appears in source)
//   - Fuzzy matching (comparing strings with tolerance for differences)
//   - Diff generation (showing differences between versions)
//   - Deduplication (detecting near-duplicate content)
//
// The algorithm is based on Ratcliff/Obershelp pattern matching with
// optimizations from Python's difflib module.
package difflib

import (
	"sort"
	"strings"
)

// Match represents a matching block between two sequences.
// It indicates that a[A:A+Size] == b[B:B+Size].
type Match struct {
	A    int // Start index in sequence a
	B    int // Start index in sequence b
	Size int // Length of the matching block
}

// OpCode represents an edit operation to transform sequence a into b.
type OpCode struct {
	Tag string // "equal", "replace", "delete", or "insert"
	I1  int    // Start index in a
	I2  int    // End index in a (exclusive)
	J1  int    // Start index in b
	J2  int    // End index in b (exclusive)
}

// SequenceMatcher compares pairs of sequences of any type.
//
// The basic algorithm finds the longest contiguous matching subsequence
// that contains no "junk" elements. The same idea is then applied
// recursively to the pieces of the sequences to the left and right
// of the matching subsequence.
//
// This does not yield minimal edit sequences, but tends to yield matches
// that "look right" to people.
type SequenceMatcher struct {
	a, b           []string
	b2j            map[string][]int // Maps elements in b to their indices
	matchingBlocks []Match          // Cached matching blocks
	opcodes        []OpCode         // Cached opcodes
	isJunk         func(string) bool
	autoJunk       bool
	bJunk          map[string]bool // Elements in b that are junk
	bPopular       map[string]bool // Non-junk elements treated as junk (too common)
}

// NewMatcher creates a new SequenceMatcher comparing sequences a and b.
func NewMatcher(a, b []string) *SequenceMatcher {
	m := &SequenceMatcher{
		autoJunk: true,
		bJunk:    make(map[string]bool),
		bPopular: make(map[string]bool),
	}
	m.SetSeqs(a, b)
	return m
}

// NewMatcherWithJunk creates a SequenceMatcher with a custom junk predicate.
// The isJunk function should return true for elements that should be ignored.
func NewMatcherWithJunk(a, b []string, isJunk func(string) bool) *SequenceMatcher {
	m := &SequenceMatcher{
		isJunk:   isJunk,
		autoJunk: true,
		bJunk:    make(map[string]bool),
		bPopular: make(map[string]bool),
	}
	m.SetSeqs(a, b)
	return m
}

// SetSeqs sets both sequences to be compared.
func (m *SequenceMatcher) SetSeqs(a, b []string) {
	m.SetSeq1(a)
	m.SetSeq2(b)
}

// SetSeq1 sets the first sequence. The second sequence is not changed.
// This is more efficient than SetSeqs when comparing one sequence against many.
func (m *SequenceMatcher) SetSeq1(a []string) {
	m.a = a
	m.matchingBlocks = nil
	m.opcodes = nil
}

// SetSeq2 sets the second sequence. The first sequence is not changed.
// SequenceMatcher caches information about the second sequence, so when
// comparing one sequence S against many, use SetSeq2(S) once and call
// SetSeq1(x) for each other sequence.
func (m *SequenceMatcher) SetSeq2(b []string) {
	m.b = b
	m.matchingBlocks = nil
	m.opcodes = nil
	m.chainB()
}

// chainB builds the b2j mapping: for each element x in b,
// b2j[x] is a list of indices where x appears in b.
func (m *SequenceMatcher) chainB() {
	m.b2j = make(map[string][]int)
	m.bJunk = make(map[string]bool)
	m.bPopular = make(map[string]bool)

	// Build b2j ignoring junk at first
	for i, elem := range m.b {
		m.b2j[elem] = append(m.b2j[elem], i)
	}

	// Purge junk elements if isJunk is defined
	if m.isJunk != nil {
		for elem := range m.b2j {
			if m.isJunk(elem) {
				m.bJunk[elem] = true
			}
		}
		for elem := range m.bJunk {
			delete(m.b2j, elem)
		}
	}

	// Purge "popular" elements - the autojunk heuristic.
	// Elements appearing in more than 1% of the sequence (for sequences >= 200)
	// are treated as junk to speed up matching.
	n := len(m.b)
	if m.autoJunk && n >= 200 {
		ntest := n/100 + 1
		for elem, indices := range m.b2j {
			if len(indices) > ntest {
				m.bPopular[elem] = true
			}
		}
		for elem := range m.bPopular {
			delete(m.b2j, elem)
		}
	}
}

// FindLongestMatch finds the longest matching block in a[aLo:aHi] and b[bLo:bHi].
//
// Returns a Match where a[Match.A:Match.A+Match.Size] equals b[Match.B:Match.B+Match.Size].
// If no matching block is found, returns Match{aLo, bLo, 0}.
func (m *SequenceMatcher) FindLongestMatch(aLo, aHi, bLo, bHi int) Match {
	// j2len[j] = length of longest match ending with a[i-1] and b[j]
	j2len := make(map[int]int)
	bestI, bestJ, bestSize := aLo, bLo, 0

	for i := aLo; i < aHi; i++ {
		newJ2len := make(map[int]int)
		elem := m.a[i]

		// Look at all instances of a[i] in b
		// Note: if a[i] is junk or popular, it won't be in b2j
		for _, j := range m.b2j[elem] {
			if j < bLo {
				continue
			}
			if j >= bHi {
				break
			}

			// a[i] matches b[j], extend any previous match
			k := j2len[j-1] + 1
			newJ2len[j] = k
			if k > bestSize {
				bestI, bestJ, bestSize = i-k+1, j-k+1, k
			}
		}
		j2len = newJ2len
	}

	// Extend the match by non-junk elements on each end.
	// Popular elements aren't in b2j, so extend to include them.
	for bestI > aLo && bestJ > bLo &&
		!m.isBJunk(m.b[bestJ-1]) &&
		m.a[bestI-1] == m.b[bestJ-1] {
		bestI--
		bestJ--
		bestSize++
	}
	for bestI+bestSize < aHi && bestJ+bestSize < bHi &&
		!m.isBJunk(m.b[bestJ+bestSize]) &&
		m.a[bestI+bestSize] == m.b[bestJ+bestSize] {
		bestSize++
	}

	// Extend to include matching junk on each end
	for bestI > aLo && bestJ > bLo &&
		m.isBJunk(m.b[bestJ-1]) &&
		m.a[bestI-1] == m.b[bestJ-1] {
		bestI--
		bestJ--
		bestSize++
	}
	for bestI+bestSize < aHi && bestJ+bestSize < bHi &&
		m.isBJunk(m.b[bestJ+bestSize]) &&
		m.a[bestI+bestSize] == m.b[bestJ+bestSize] {
		bestSize++
	}

	return Match{bestI, bestJ, bestSize}
}

// isBJunk returns true if elem is in bJunk
func (m *SequenceMatcher) isBJunk(elem string) bool {
	return m.bJunk[elem]
}

// GetMatchingBlocks returns a list of matching blocks.
//
// Each Match describes a matching subsequence: a[A:A+Size] == b[B:B+Size].
// The matches are monotonically increasing in A and B.
//
// The last Match is always a dummy (len(a), len(b), 0), and is the only
// Match with Size == 0.
func (m *SequenceMatcher) GetMatchingBlocks() []Match {
	if m.matchingBlocks != nil {
		return m.matchingBlocks
	}

	la, lb := len(m.a), len(m.b)

	// Use an iterative approach instead of recursion to avoid stack overflow
	type block struct {
		aLo, aHi, bLo, bHi int
	}
	queue := []block{{0, la, 0, lb}}
	var matchingBlocks []Match

	for len(queue) > 0 {
		// Pop from queue
		b := queue[len(queue)-1]
		queue = queue[:len(queue)-1]

		match := m.FindLongestMatch(b.aLo, b.aHi, b.bLo, b.bHi)
		if match.Size > 0 {
			matchingBlocks = append(matchingBlocks, match)
			// Process left side
			if b.aLo < match.A && b.bLo < match.B {
				queue = append(queue, block{b.aLo, match.A, b.bLo, match.B})
			}
			// Process right side
			if match.A+match.Size < b.aHi && match.B+match.Size < b.bHi {
				queue = append(queue, block{match.A + match.Size, b.aHi, match.B + match.Size, b.bHi})
			}
		}
	}

	// Sort by A index
	sort.Slice(matchingBlocks, func(i, j int) bool {
		if matchingBlocks[i].A != matchingBlocks[j].A {
			return matchingBlocks[i].A < matchingBlocks[j].A
		}
		return matchingBlocks[i].B < matchingBlocks[j].B
	})

	// Collapse adjacent equal blocks
	var nonAdjacent []Match
	i1, j1, k1 := 0, 0, 0
	for _, blk := range matchingBlocks {
		i2, j2, k2 := blk.A, blk.B, blk.Size
		if i1+k1 == i2 && j1+k1 == j2 {
			// Adjacent - extend first block
			k1 += k2
		} else {
			if k1 > 0 {
				nonAdjacent = append(nonAdjacent, Match{i1, j1, k1})
			}
			i1, j1, k1 = i2, j2, k2
		}
	}
	if k1 > 0 {
		nonAdjacent = append(nonAdjacent, Match{i1, j1, k1})
	}

	// Add sentinel
	nonAdjacent = append(nonAdjacent, Match{la, lb, 0})

	m.matchingBlocks = nonAdjacent
	return m.matchingBlocks
}

// GetOpcodes returns a list of operations to transform a into b.
//
// Each OpCode has a Tag (one of "replace", "delete", "insert", "equal")
// and indices I1, I2, J1, J2 meaning:
//   - "replace": a[I1:I2] should be replaced by b[J1:J2]
//   - "delete": a[I1:I2] should be deleted (J1 == J2)
//   - "insert": b[J1:J2] should be inserted at a[I1:I1] (I1 == I2)
//   - "equal": a[I1:I2] == b[J1:J2]
func (m *SequenceMatcher) GetOpcodes() []OpCode {
	if m.opcodes != nil {
		return m.opcodes
	}

	i, j := 0, 0
	var opcodes []OpCode

	for _, match := range m.GetMatchingBlocks() {
		ai, bj, size := match.A, match.B, match.Size

		var tag string
		if i < ai && j < bj {
			tag = "replace"
		} else if i < ai {
			tag = "delete"
		} else if j < bj {
			tag = "insert"
		}

		if tag != "" {
			opcodes = append(opcodes, OpCode{tag, i, ai, j, bj})
		}

		i, j = ai+size, bj+size
		if size > 0 {
			opcodes = append(opcodes, OpCode{"equal", ai, i, bj, j})
		}
	}

	m.opcodes = opcodes
	return m.opcodes
}

// Ratio returns the similarity ratio between 0 and 1.
//
// Where T is the total number of elements in both sequences and M is the
// number of matches, this is 2.0*M / T.
//
// Returns 1.0 if both sequences are identical, 0.0 if they have nothing in common.
func (m *SequenceMatcher) Ratio() float64 {
	matches := 0
	for _, match := range m.GetMatchingBlocks() {
		matches += match.Size
	}
	return calculateRatio(matches, len(m.a)+len(m.b))
}

// QuickRatio returns an upper bound on Ratio() relatively quickly.
//
// This views a and b as multisets and counts the intersection, which
// doesn't consider order but is an upper bound on actual matches.
func (m *SequenceMatcher) QuickRatio() float64 {
	// Count elements in b
	fullBCount := make(map[string]int)
	for _, elem := range m.b {
		fullBCount[elem]++
	}

	// Count matching elements (ignoring order)
	avail := make(map[string]int)
	matches := 0
	for _, elem := range m.a {
		n, ok := avail[elem]
		if !ok {
			n = fullBCount[elem]
		}
		avail[elem] = n - 1
		if n > 0 {
			matches++
		}
	}

	return calculateRatio(matches, len(m.a)+len(m.b))
}

// RealQuickRatio returns an upper bound on Ratio() very quickly.
//
// This simply uses min(len(a), len(b)) as an upper bound on matches.
func (m *SequenceMatcher) RealQuickRatio() float64 {
	la, lb := len(m.a), len(m.b)
	minLen := la
	if lb < la {
		minLen = lb
	}
	return calculateRatio(minLen, la+lb)
}

// calculateRatio computes 2.0 * matches / length, handling empty sequences.
func calculateRatio(matches, length int) float64 {
	if length == 0 {
		return 1.0
	}
	return 2.0 * float64(matches) / float64(length)
}

// GetCloseMatches returns the best "good enough" matches from possibilities.
//
// word is the sequence to match against.
// possibilities is a list of sequences to compare with.
// n is the maximum number of matches to return (default 3).
// cutoff is the minimum similarity ratio required (default 0.6).
//
// The results are sorted by similarity, most similar first.
func GetCloseMatches(word []string, possibilities [][]string, n int, cutoff float64) [][]string {
	if n <= 0 {
		n = 3
	}
	if cutoff < 0 || cutoff > 1 {
		cutoff = 0.6
	}

	type scored struct {
		score float64
		seq   []string
	}
	var results []scored

	m := NewMatcher(nil, word)
	for _, x := range possibilities {
		m.SetSeq1(x)
		if m.RealQuickRatio() >= cutoff &&
			m.QuickRatio() >= cutoff &&
			m.Ratio() >= cutoff {
			results = append(results, scored{m.Ratio(), x})
		}
	}

	// Sort by score descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	// Return top n
	if len(results) > n {
		results = results[:n]
	}

	output := make([][]string, len(results))
	for i, r := range results {
		output[i] = r.seq
	}
	return output
}

// SetAutoJunk controls the automatic junk heuristic.
// When enabled (default), elements appearing in more than 1% of sequences
// of 200+ elements are treated as junk for matching purposes.
func (m *SequenceMatcher) SetAutoJunk(enabled bool) {
	if m.autoJunk != enabled {
		m.autoJunk = enabled
		if m.b != nil {
			m.chainB() // Rebuild b2j with new setting
		}
	}
}

// =====================================================
// String convenience functions for common use cases
// =====================================================

// StringRatio returns the similarity ratio between two strings.
// This tokenizes by whitespace and compares word sequences.
func StringRatio(a, b string) float64 {
	return NewMatcher(strings.Fields(a), strings.Fields(b)).Ratio()
}

// CharRatio returns the similarity ratio comparing character by character.
func CharRatio(a, b string) float64 {
	aChars := make([]string, 0, len(a))
	bChars := make([]string, 0, len(b))
	for _, c := range a {
		aChars = append(aChars, string(c))
	}
	for _, c := range b {
		bChars = append(bChars, string(c))
	}
	return NewMatcher(aChars, bChars).Ratio()
}

// FindBestMatch finds where needle best appears in haystack.
// Returns the start/end word indices and the similarity ratio.
// Uses a sliding window approach for finding partial matches.
//
// This is useful for aligning extracted facts back to source text.
func FindBestMatch(needle, haystack string) (start, end int, ratio float64) {
	needleWords := strings.Fields(needle)
	haystackWords := strings.Fields(haystack)
	return FindBestMatchWords(needleWords, haystackWords)
}

// FindBestMatchWords finds where needle words best appear in haystack words.
// Returns the start/end indices and similarity ratio.
func FindBestMatchWords(needle, haystack []string) (start, end int, ratio float64) {
	if len(needle) == 0 || len(haystack) == 0 {
		return 0, 0, 0
	}

	// If needle is longer than haystack, compare directly
	if len(needle) >= len(haystack) {
		m := NewMatcher(needle, haystack)
		return 0, len(haystack), m.Ratio()
	}

	bestStart, bestEnd := 0, len(needle)
	bestRatio := 0.0

	// Sliding window of increasing sizes
	minWindow := len(needle)
	maxWindow := min(len(needle)*2, len(haystack))

	for windowSize := minWindow; windowSize <= maxWindow; windowSize++ {
		for startIdx := 0; startIdx <= len(haystack)-windowSize; startIdx++ {
			window := haystack[startIdx : startIdx+windowSize]

			// Quick pre-check: count common words (use low threshold to allow fuzzy matches)
			if !hasMinOverlap(needle, window, 0.25) {
				continue
			}

			m := NewMatcher(needle, window)
			r := m.Ratio()
			if r > bestRatio {
				bestRatio = r
				bestStart = startIdx
				bestEnd = startIdx + windowSize
			}

			// Early exit if we found a very good match
			if r > 0.95 {
				return bestStart, bestEnd, bestRatio
			}
		}
	}

	return bestStart, bestEnd, bestRatio
}

// hasMinOverlap is a fast pre-check that counts word overlap.
// Returns true if the overlap ratio is at least minRatio.
func hasMinOverlap(a, b []string, minRatio float64) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}

	// Build set of words in b
	bSet := make(map[string]int)
	for _, w := range b {
		bSet[w]++
	}

	// Count words from a that appear in b
	overlap := 0
	for _, w := range a {
		if count := bSet[w]; count > 0 {
			overlap++
			bSet[w]--
		}
	}

	return float64(overlap)/float64(len(a)) >= minRatio
}

// min returns the smaller of two ints
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
