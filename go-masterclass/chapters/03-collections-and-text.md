# Chapter 03 — Collections and Text

## Title and overview

Slices, maps, and strings are the everyday containers in Go. Their behavior around shared backing arrays, nil values, iteration order, and UTF-8 can create subtle production bugs when it stays implicit. This chapter makes those rules visible and builds a word-frequency command-line tool that handles Unicode text and deterministic output.

## Learning objectives

After this chapter you can:

- Distinguish arrays from slices and reason about length, capacity, and backing-array sharing.
- Use append, copy, and the slices package without accidental aliasing.
- Create and update maps safely, including nil-map and iteration-order behavior.
- Distinguish bytes, runes, and UTF-8 encoded strings.
- Parse and format text and numbers with strings and strconv.
- Build output efficiently with strings.Builder when repeated concatenation is needed.
- Normalize, count, sort, and report words deterministically.

## Concepts

### 1. Arrays, slices, length, and capacity

An array has a fixed length that is part of its type. A slice is a small descriptor over an underlying array, with a pointer, length, and capacity. Most application code uses slices. A slice can be nil; its length and capacity are zero. An empty non-nil slice also has length zero but can be distinguished with a nil check.

The two-index slice expression chooses a half-open range: start is included, end is excluded. The result's capacity extends from its first element to the backing array's end. The three-index form also limits capacity, which can prevent append from reusing elements beyond the selected range.

~~~go
package main

import "fmt"

func main() {
	regionCodes := [2]string{"US-1", "EU-1"}
	copiedCodes := regionCodes
	copiedCodes[0] = "US-2"
	var absent []string
	ready := make([]string, 2, 5)
	ready[0], ready[1] = "invoice-1", "invoice-2"
	window := ready[1:2]
	limited := ready[1:2:2]
	fmt.Println("array copy:", copiedCodes, "original:", regionCodes)
	fmt.Println("nil:", absent == nil, "len/cap:", len(absent), cap(absent))
	fmt.Println("ready len/cap:", len(ready), cap(ready))
	fmt.Println("window len/cap:", len(window), cap(window))
	fmt.Println("limited len/cap:", len(limited), cap(limited))
}
~~~

Expected output:

~~~text
array copy: [US-2 EU-1] original: [US-1 EU-1]
nil: true len/cap: 0 0
ready len/cap: 2 5
window len/cap: 1 4
limited len/cap: 1 1
~~~

A slice is not the array itself. Copying a slice value copies the descriptor, not the elements. Two slices can therefore refer to the same storage. Capacity is an implementation-relevant property because append may use spare capacity instead of allocating a new array.

> **Common mistakes:** Assuming an empty slice is nil; assuming a slice assignment clones elements; indexing by capacity instead of length; assuming append always allocates.

> **Idiomatic way:** Use len to check accessible elements. Treat capacity as a performance and aliasing detail, and make independent copies when ownership requires them.

#### Mid-chapter task 1 — Repair an aliased order batch

**Description:** A function receives a slice of order IDs and should return an independent copy of the first n IDs.

**Requirements:** Implement a helper that validates n, returns an error when n is outside 0..len(input), and guarantees later changes to the returned slice do not modify input. Preserve nil input when n is zero only if you document that choice.

**Example input/output:** Input ["ORD-7", "ORD-8", "ORD-9"], n=2 returns ["ORD-7", "ORD-8"]. Changing result[0] to "changed" leaves input[0] as "ORD-7".

**Hint:** Allocate a destination of length n and use copy, or use slices.Clone before cutting down.

**Difficulty:** Easy.

**Reference:** [Task 1 solution](../solutions/ch03/task01/README.md).

### 2. append, aliasing, copy, and slices

append returns a slice. Always use the returned value because the operation may allocate a larger backing array. If capacity is available, append writes into shared storage. A subslice can expose mutations to another slice even when it has a different length.

The built-in copy copies up to the shorter length. In Go 1.23, the standard library slices package provides Clone, Clip, Delete, Insert, Sort, and other generic helpers. These helpers operate on slices; some mutate the original backing storage. Read each function's contract rather than assuming every helper creates a deep copy. For slices of pointers or structs containing pointers, Clone copies elements shallowly.

~~~go
package main

import (
	"fmt"
	"slices"
)

func main() {
	batch := make([]string, 2, 4)
	batch[0], batch[1] = "PAY-1", "PAY-2"
	view := batch[:1]
	view = append(view, "PAY-3")
	fmt.Println("batch after shared append:", batch)
	fmt.Println("view:", view)

	isolated := slices.Clone(batch)
	isolated[0] = "PAY-9"
	fmt.Println("original first:", batch[0], "clone first:", isolated[0])

	copyTarget := make([]string, len(batch))
	count := copy(copyTarget, batch)
	fmt.Println("copied:", count, copyTarget)
}
~~~

Expected output:

~~~text
batch after shared append: [PAY-1 PAY-3]
view: [PAY-1 PAY-3]
original first: PAY-1 clone first: PAY-9
copied: 2 [PAY-1 PAY-3]
~~~

The append through view reuses batch's spare capacity and overwrites the element at index 1. This is why APIs should document whether they retain or mutate slices. A full slice expression can cap view at its length to force the append to allocate, but an explicit clone communicates ownership more clearly.

> **Warning:** Slice aliasing can become a data race when two goroutines mutate overlapping elements. Copying only the slice header does not create concurrency isolation.

> **Idiomatic way:** Return the result of append; clone when a caller needs independent ownership; avoid exposing mutable internal slices from long-lived objects.

### 3. Maps and deterministic iteration

A map associates comparable keys with values. The zero value of a map is nil: lookup, len, delete, and range are safe, but assigning a new key panics. Use make or a map literal before writes. A map lookup can return both value and presence, which distinguishes a missing key from a stored zero value.

Map iteration order is unspecified and may vary between iterations. Do not use map range to create stable reports, tests, signatures, or user-visible ordering. Collect keys and sort them when deterministic output matters. The slices package includes sorting helpers for ordered values.

~~~go
package main

import (
	"fmt"
	"slices"
)

func main() {
	var totals map[string]int
	fmt.Println("nil lookup:", totals["ACME"], "length:", len(totals))
	totals = make(map[string]int)
	totals["ACME"] += 3
	totals["NORTH"] += 1
	value, found := totals["MISSING"]
	fmt.Println("missing:", value, found)
	customers := make([]string, 0, len(totals))
	for customer := range totals {
		customers = append(customers, customer)
	}
	slices.Sort(customers)
	for _, customer := range customers {
		fmt.Println(customer, totals[customer])
	}
}
~~~

Expected output:

~~~text
nil lookup: 0 length: 0
missing: 0 false
ACME 3
NORTH 1
~~~

The nil map allows reads but not assignment. This often matters when decoding optional JSON fields or constructing a zero-value struct. If a type should support writes from its zero value, initialize the map lazily before the first assignment.

> **Common mistakes:** Writing to a nil map; assuming range order is stable; using a plain lookup when zero is a valid value; mutating a map concurrently without synchronization.

> **Idiomatic way:** Initialize maps with make or literals, use the comma-ok form when presence matters, and sort keys for output.

#### Mid-chapter task 2 — Sorted customer totals

**Description:** Count customer order IDs by customer and return sorted rows.

**Requirements:** Count each input customer occurrence. Return a new slice sorted by customer name ascending. Empty input returns an empty result without error. Do not promise map iteration order.

**Example input/output:** ["NORTH", "ACME", "NORTH"] returns [{"ACME",1}, {"NORTH",2}].

**Hint:** Count with a map, collect map entries into a slice, then use slices.SortFunc.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch03/task02/README.md).

### 4. Strings, bytes, runes, and UTF-8

A Go string is an immutable byte sequence, commonly UTF-8 text. len(string) counts bytes, not human-visible characters. Indexing a string returns one byte. Ranging over a string decodes UTF-8 and yields each rune plus the byte offset where it begins. A rune is an int32 Unicode code point; it is not necessarily a displayed grapheme. For example, an accented letter may be a base rune plus a combining mark, and emoji can comprise multiple code points joined together.

Use byte operations for protocols or ASCII-only data when the encoding contract says bytes matter. Use range for Unicode code points. Use unicode and unicode/utf8 when classification or validation matters. If invalid UTF-8 input is possible, decide explicitly whether to reject it or replace invalid encodings; ranging yields RuneError for malformed sequences.

~~~go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	text := "café"
	fmt.Println("bytes:", len(text), "runes:", utf8.RuneCountInString(text))
	for offset, character := range text {
		fmt.Printf("byte %d: %q\n", offset, character)
	}
	fmt.Println("first byte:", text[0])
}
~~~

Expected output:

~~~text
bytes: 5 runes: 4
byte 0: 'c'
byte 1: 'a'
byte 2: 'f'
byte 3: 'é'
first byte: 99
~~~

The final rune starts at byte offset 3 and takes two UTF-8 bytes. The byte index prints the numeric code for 'c'. Rune count is not a visual character count; use a grapheme-aware library only if product requirements need user-perceived character segmentation.

> **Common mistakes:** Treating len as a character count; slicing a string at an arbitrary byte offset and splitting a rune; assuming rune count equals visible glyph count.

> **Idiomatic way:** Preserve strings as UTF-8, range over them to process code points, and keep byte offsets when slicing so you only cut at known rune boundaries.

### 5. strings, strconv, and strings.Builder

The strings package provides search, split, trim, replacement, and case conversion. Unicode-aware case conversion uses Unicode rules, but language-sensitive collation and casing can be more complex than strings.ToLower. The strconv package parses and formats primitive values with explicit error handling. Never ignore a parse error for untrusted input.

String concatenation is clear for a few values. In a loop, repeatedly using += can allocate and copy accumulated data many times. strings.Builder provides an efficient way to build text incrementally. Its String method returns the assembled text; do not copy a non-zero Builder value.

~~~go
package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	line := "  invoice-42, 1700  "
	fields := strings.Split(strings.TrimSpace(line), ",")
	id := strings.TrimSpace(fields[0])
	cents, err := strconv.ParseInt(strings.TrimSpace(fields[1]), 10, 64)
	if err != nil {
		fmt.Println("invalid cents")
		return
	}
	var report strings.Builder
	fmt.Fprintf(&report, "%s: %d cents\n", strings.ToUpper(id), cents)
	fmt.Fprintf(&report, "display label: %q\n", id)
	fmt.Print(report.String())
}
~~~

Expected output:

~~~text
INVOICE-42: 1700 cents
display label: "invoice-42"
~~~

The example assumes two comma-separated fields. Production parsers should validate field count before indexing and report malformed input clearly. strconv.ParseInt does not trim spaces itself; trim at the boundary when whitespace is allowed.

> **Tip:** A Builder is for efficient assembly, not a reason to replace clear formatting calls for a tiny fixed string.

> **Common mistakes:** Indexing fields without checking length; ignoring parse errors; confusing string byte length with rune count; copying a Builder after use.

> **Idiomatic way:** Trim and validate input before conversion. Use strconv for primitive formats and Builder for repeated assembly.

#### Mid-chapter task 3 — Unicode word statistics

**Description:** Count words in a text with Unicode letters and digits.

**Requirements:** Treat any sequence of Unicode letters or digits as a word. Normalize by lowercasing each token with strings.ToLower. Return word counts without relying on map iteration order. Define how apostrophes and underscores behave; the default is separators. Handle empty input.

**Example input/output:** “Pay café PAY” yields sorted counts: café 1, pay 2. Empty string yields no rows.

**Hint:** Scan runes and use unicode.IsLetter or unicode.IsDigit to find token boundaries; then sort the resulting keys.

**Difficulty:** Medium.

**Reference:** [Task 3 solution](../solutions/ch03/task03/README.md).

## Chapter project — Word-Frequency CLI

### Overview and learning goals

Build a command-line report that counts normalized words from files or standard input and prints a deterministic frequency table. It reinforces slice ownership, map updates, Unicode processing, parsing flags, sorting, and Builder-backed output.

### Functional requirements

1. Read text from one or more file paths; with no paths, read standard input.
2. Count tokens composed of Unicode letters and digits. Treat punctuation, whitespace, apostrophes, and underscores as separators.
3. Normalize each token with unicode-aware lowercase conversion.
4. Support -top N to limit output to the N most frequent words. Reject negative N; zero means show all.
5. Sort by count descending, then word ascending for ties.
6. Print a header and one word/count row per result. Empty input prints a header and no rows.
7. Report file and parsing errors to stderr and exit non-zero.
8. Avoid loading all source files into one combined string; scan each reader incrementally with a documented maximum token size.

### Non-functional requirements

- Use only the standard library.
- Keep tokenization and counting independent from command-line I/O.
- Handle UTF-8 explicitly and document malformed input behavior.
- Use tests for token boundaries, Unicode, ties, empty input, and top-N selection.
- Avoid depending on map iteration order.

### File structure

~~~text
ch03-wordfreq/
├── go.mod
├── README.md
├── main.go
├── main_test.go
└── wordfreq/
    ├── count.go
    └── count_test.go
~~~

### File-by-file description

- go.mod: module path and go 1.23; no dependency declarations.
- README.md: usage, token rules, maximum token length, examples, and test commands; no implementation copy.
- main.go: flags, stdin/file opening, reader iteration, error reporting, and process exit; no token counting algorithm.
- main_test.go: CLI orchestration tests through an injectable run function; no duplicate tokenizer tests.
- wordfreq/count.go: Count reader/token stream, Result rows, deterministic sorting, top-N selection, and report formatting; no os.Stdin or process exit.
- wordfreq/count_test.go: table-driven tokenization, Unicode, ordering, empty-input, and limit tests; no terminal dependencies.

### Step-by-step build guide

1. Define Result with Word and Count fields, then write a function that converts a count map to deterministically sorted rows.
2. Implement tokenization over runes. Keep a token buffer, append letters and digits, and flush at every other rune and at EOF.
3. Normalize the finished token, increment the map, and set a maximum token size. Choose whether exceeding it is an error or a hard boundary and document the choice.
4. Process an io.Reader incrementally with bufio.Reader or a Scanner whose buffer limit you explicitly configure. Do not assume Scanner's default token size suits arbitrary reports.
5. Add top-N selection after deterministic sorting. Count sorts descending; ties sort ascending by word.
6. Implement formatting with strings.Builder or fmt.Fprint. Keep it deterministic and test exact output.
7. Make a run function accept arguments, stdin, stdout, and stderr so tests avoid os.Exit. main translates its returned error to exit status.
8. Read each file with os.Open, close it promptly, and wrap errors with the file path. Do not defer every file close in the outer loop.
9. Run the documented sample and compare output byte-for-byte with README.

### Acceptance criteria

- go test ./... passes, including Unicode, tie ordering, empty input, and top-N tests.
- go vet ./... passes and gofmt has been applied.
- Piping “Pay café PAY” into the command prints café with count 1 and pay with count 2, in alphabetical order for ties.
- Given “beta alpha beta gamma alpha”, results sort alpha 2, beta 2, gamma 1 because ties use ascending word order.
- A missing file returns non-zero and identifies the path on stderr.
- A large input is read incrementally and a too-long token follows the documented policy.

### Stretch goals

- Support JSON output with encoding/json while preserving deterministic order through an array.
- Add an option to count distinct words only.
- Add a Unicode normalization mode using a well-established external package, after documenting that canonical normalization is not provided by the standard library alone.

**Reference solution:** [Word-Frequency CLI](../solutions/ch03/project/README.md).

## Recap

- Arrays have fixed size; slices describe a view over an underlying array.
- Slice assignment copies the descriptor, not the elements.
- append may reuse spare capacity and mutate storage visible through aliases.
- copy and slices.Clone copy elements, but pointer-containing elements are still shallow copies.
- Nil maps can be read but must be initialized before assignment.
- Map iteration order is unspecified; sort keys or rows for stable output.
- Strings are bytes, while ranging decodes UTF-8 into runes and byte offsets.
- Runes are code points, not necessarily user-visible grapheme clusters.
- Parse untrusted values with strconv and check errors.
- Use strings.Builder when constructing output incrementally and keep it local.

## Self-check quiz

1. What is copied when assigning one slice variable to another?
2. Why can append on a subslice unexpectedly change another slice?
3. Which operations are safe on a nil map, and which operation panics?
4. What does range over a string yield for each iteration?
5. Why sort map-derived rows before printing a report?

<details>
<summary>Answers</summary>

1. The slice descriptor; both descriptors can still refer to the same backing array.
2. The subslice may have spare capacity and append can reuse and write into that shared backing array.
3. Lookup, len, delete, and range are safe; assigning a new key panics.
4. A byte offset and a decoded rune.
5. Map iteration order is unspecified, so sorting makes output deterministic.

</details>

## Further reading

- [A Tour of Go: Slices](https://go.dev/tour/moretypes/7)
- [Go specification: Slice expressions](https://go.dev/ref/spec#Slice_expressions)
- [Effective Go: Slices](https://go.dev/doc/effective_go#slices)
- [Go Blog: Go slices: usage and internals](https://go.dev/blog/slices-intro)
- [Go Proverbs](https://go-proverbs.github.io/)
- [bytes](https://pkg.go.dev/bytes), [strings](https://pkg.go.dev/strings), [strconv](https://pkg.go.dev/strconv), [unicode](https://pkg.go.dev/unicode), [unicode/utf8](https://pkg.go.dev/unicode/utf8), [slices](https://pkg.go.dev/slices)

