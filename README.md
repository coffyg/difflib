# difflib

Go implementation of sequence matching and comparison utilities, inspired by Python's difflib.

## Features

- **SequenceMatcher** - Find longest matching subsequences between two slices
- **Ratio** - Calculate similarity ratio between sequences (0.0 to 1.0)
- **GetMatchingBlocks** - Get positions of all matching blocks
- **GetOpcodes** - Get list of operations to transform one sequence into another

## Installation

```bash
go get github.com/coffyg/difflib
```

## Usage

```go
import "github.com/coffyg/difflib"

// Compare two strings tokenized into words
a := strings.Fields("hello world foo bar")
b := strings.Fields("hello foo bar baz")

matcher := difflib.NewMatcher(a, b)

// Get similarity ratio (0-1)
ratio := matcher.Ratio()  // ~0.6

// Get matching blocks
blocks := matcher.GetMatchingBlocks()
// [{0 0 1} {2 1 2} {4 4 0}]  // (i, j, size) tuples

// Get opcodes for transformation
ops := matcher.GetOpcodes()
// [{"equal", 0, 1, 0, 1}, {"delete", 1, 2, 1, 1}, ...]
```

## Use Cases

- **Text alignment** - Find where extracted text appears in source document
- **Fuzzy matching** - Compare strings with tolerance for minor differences
- **Diff generation** - Show differences between versions
- **Deduplication** - Detect near-duplicate content

## License

MIT
