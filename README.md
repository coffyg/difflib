# difflib

Go implementation of sequence matching and comparison utilities, inspired by Python's difflib.

## Features

- **SequenceMatcher** - Find longest matching subsequences between two slices
- **Ratio** - Calculate similarity ratio between sequences (0.0 to 1.0)
- **GetMatchingBlocks** - Get positions of all matching blocks
- **GetOpcodes** - Get list of operations to transform one sequence into another
- **FindBestMatch** - Sliding window search to find where a phrase appears in text
- **String convenience functions** - Easy comparison of strings by words or characters

## Installation

```bash
go get github.com/coffyg/difflib
```

## Usage

### Basic Sequence Matching

```go
import "github.com/coffyg/difflib"
import "strings"

// Compare two strings tokenized into words
a := strings.Fields("hello world foo bar")
b := strings.Fields("hello foo bar baz")

matcher := difflib.NewMatcher(a, b)

// Get similarity ratio (0-1)
ratio := matcher.Ratio()  // ~0.6

// Get matching blocks
blocks := matcher.GetMatchingBlocks()
// [{0 0 1} {2 1 2} {4 4 0}]  // (A, B, Size) - a[A:A+Size] == b[B:B+Size]

// Get opcodes for transformation
ops := matcher.GetOpcodes()
// [{"equal", 0, 1, 0, 1}, {"delete", 1, 2, 1, 1}, ...]
```

### String Convenience Functions

```go
// Compare strings by words (whitespace-separated)
ratio := difflib.StringRatio("the quick brown fox", "the lazy brown dog")
// 0.5 (shares "the" and "brown")

// Compare strings character by character
ratio := difflib.CharRatio("appel", "apple")
// ~0.8

// Find where a phrase appears in text
haystack := "The quick brown fox jumps over the lazy dog"
needle := "brown fox jumps"
start, end, ratio := difflib.FindBestMatch(needle, haystack)
// start=2, end=5, ratio=1.0 (exact match at words[2:5])
```

### With Junk Filtering

```go
// Ignore spaces when matching
isJunk := func(s string) bool { return s == " " }
matcher := difflib.NewMatcherWithJunk(chars1, chars2, isJunk)
```

## Use Cases

- **Text alignment** - Find where extracted text appears in source document
- **Fuzzy matching** - Compare strings with tolerance for minor differences
- **Diff generation** - Show differences between versions
- **Deduplication** - Detect near-duplicate content
- **Fact extraction** - Align LLM-extracted facts back to source text

## Algorithm

The algorithm is based on Ratcliff/Obershelp pattern matching:

1. Find the longest contiguous matching subsequence (LCS)
2. Recursively find LCS in parts before and after the match
3. Chain all matches together

Key optimizations from Python's difflib:
- **b2j mapping** - O(1) lookup of element positions in sequence b
- **Autojunk heuristic** - Elements appearing >1% in sequences ≥200 are treated as junk
- **Iterative instead of recursive** - Avoids stack overflow on large sequences

## Performance

Benchmarks on Intel i7-13700:

| Operation | Time | Allocations |
|-----------|------|-------------|
| Ratio (cached) | 2ns | 0 |
| GetMatchingBlocks | 3μs | 49 |
| Long sequences (1000 elements) | 116μs | 1191 |
| StringRatio | 4μs | 42 |
| FindBestMatch | 5μs | 50 |

## API Reference

### Types

```go
type Match struct {
    A, B, Size int  // a[A:A+Size] == b[B:B+Size]
}

type OpCode struct {
    Tag      string  // "equal", "replace", "delete", "insert"
    I1, I2   int     // a[I1:I2]
    J1, J2   int     // b[J1:J2]
}
```

### SequenceMatcher Methods

- `NewMatcher(a, b []string)` - Create matcher
- `NewMatcherWithJunk(a, b, isJunk)` - Create with junk predicate
- `SetSeqs(a, b)` / `SetSeq1(a)` / `SetSeq2(b)` - Update sequences
- `Ratio() float64` - Similarity 0-1
- `QuickRatio() float64` - Upper bound on Ratio (faster)
- `RealQuickRatio() float64` - Looser upper bound (fastest)
- `GetMatchingBlocks() []Match` - All matching subsequences
- `GetOpcodes() []OpCode` - Edit operations
- `FindLongestMatch(aLo, aHi, bLo, bHi) Match` - Find longest match in range
- `SetAutoJunk(bool)` - Enable/disable autojunk heuristic

### Convenience Functions

- `StringRatio(a, b string) float64` - Compare by words
- `CharRatio(a, b string) float64` - Compare by characters
- `FindBestMatch(needle, haystack string) (start, end int, ratio float64)` - Find phrase in text
- `FindBestMatchWords(needle, haystack []string) (start, end int, ratio float64)` - Word-level search
- `GetCloseMatches(word, possibilities, n, cutoff)` - Best matches from list

## License

MIT
