# 05 · Arrays, Collections, Iteration and Text

## Overview

Arrays and collections organize data. Iteration protocols explain how for...of, spread, and generators consume values. Text processing requires care because JavaScript strings use UTF-16 code units while people perceive grapheme clusters. Dates, regular expressions, and JSON each have boundaries that can affect API correctness.

## Learning objectives

- Choose an array method based on mutation, ordering, and data shape.
- Explain array iteration, Map/Set, iterable and iterator protocols, and generators.
- Distinguish code units, code points, and grapheme clusters.
- Handle dates, regex input, and JSON serialization deliberately.
- Recognize sorting, parseInt/map, ReDoS, timezone, and BigInt JSON pitfalls.

## Arrays and collections

Arrays are objects with indexed properties and a length rule. Methods such as sort mutate the receiver. toSorted returns a sorted copy. Default sort compares string forms, so provide a numeric comparator. Passing parseInt directly to map is a common bug because map supplies value, index, and array while parseInt treats the second argument as radix.

~~~text
array [9, 80, 7]
  ├─ sort()       mutates, compares string forms by default
  ├─ toSorted(fn) returns a sorted copy using comparator
  ├─ map(fn)      passes value, index, array
  └─ with(i, x)   returns a copy with one index replaced
~~~

### Predict the output 1

<!-- source-file: solutions/ch05/examples/array-1/run.js -->
~~~js
console.log([9, 80, 7].sort().join(","));
~~~

<details><summary>Answer and reasoning</summary>

7,80,9. Default sort compares strings lexicographically. The values become "9", "80", and "7" before ordering, so "7" comes before "80", which comes before "9".
</details>

### Predict the output 2

<!-- source-file: solutions/ch05/examples/array-2/run.js -->
~~~js
console.log(["10", "10", "10"].map(parseInt).join(","));
~~~

<details><summary>Answer and reasoning</summary>

10,NaN,2. map passes index as parseInt's radix. The calls become parseInt("10", 0), parseInt("10", 1), and parseInt("10", 2). Radix one is invalid. In base two, "10" is two.
</details>

### Predict the output 3

<!-- source-file: solutions/ch05/examples/array-3/run.js -->
~~~js
const values = [3, 1, 2];
const sorted = values.toSorted((a, b) => a - b);
const changed = sorted.with(0, 9);
console.log(values.join(""), sorted.join(""), changed.join(""));
~~~

<details><summary>Answer and reasoning</summary>

Output is 312, 123, and 923. toSorted copies before sorting. with returns another array with the selected element replaced. The original remains unchanged.
</details>

Map stores key/value pairs and remembers insertion order. Set stores unique values. Both use SameValueZero comparisons, which treat NaN as equal to itself and positive and negative zero as equal.

<!-- source-file: solutions/ch05/examples/map-set/run.js -->
~~~js
const uniqueAccounts = new Set(["ac-1", "ac-1", "ac-2"]);
const labels = new Map([["ac-1", "operating"], ["ac-2", "reserve"]]);
console.log(uniqueAccounts.size, labels.get("ac-2"));
~~~

Expected output

~~~text
2 reserve
~~~

Why it works this way: arrays specialize object property behavior for integer-like indices. Map avoids ordinary-object key coercion and supports arbitrary key values. Non-mutating array methods make ownership boundaries easier to reason about.

> **Common misconception** sort returns a new array. sort mutates. Use toSorted or copy first.

> **Idiomatic way** Pass an explicit numeric comparator for numeric ordering and wrap parseInt when mapping strings.

> **Interview Question** Why does parseInt with map often surprise? **Model answer** map passes the index as the second callback argument, which parseInt interprets as radix.

> **Interview Question** When prefer Map over an object? **Model answer** When keys are dynamic values, insertion order matters, or object prototype keys and string coercion are undesirable.

### Task: immutable ledger sort

Sort a list of transaction amounts numerically without changing the source. Include duplicate values and negative values. Hint: use a comparator and a copying method. Difficulty: Easy. Reference: [Chapter 05 tasks](../../solutions/ch05/tasks/arrays.md).

## Iterables, iterators, and generators

An iterable provides a method at Symbol.iterator that returns an iterator. An iterator has next(), which returns an object with done and value. An object can be both iterable and iterator, but separating them allows independent iteration state. for...of consumes values from the iterator protocol. for...in enumerates enumerable string property keys and is not an array-value loop. A generator function creates an iterator and pauses at yield. An async iterable returns an async iterator whose next result is promise-like, consumed with for await...of.

~~~text
for...of
    │ requests next()
    ▼
iterator { next() } ──► { value, done }
    ▲
iterable[Symbol.iterator]() creates iterator
~~~

### Predict the output 1

<!-- source-file: solutions/ch05/examples/iteration-1/run.js -->
~~~js
const accountIds = ["ac-1", "ac-2"];
console.log([...accountIds].join("|"));
~~~

<details><summary>Answer and reasoning</summary>

ac-1|ac-2. Spread requests the array iterator and collects its values.
</details>

### Predict the output 2

<!-- source-file: solutions/ch05/examples/iteration-2/run.js -->
~~~js
function* batches() {
  yield 1;
  yield 2;
}
const iterator = batches();
console.log(iterator.next().value, iterator.next().value, iterator.next().done);
~~~

<details><summary>Answer and reasoning</summary>

1, 2, true. Each next resumes the generator until the next yield. The final next reaches the end and marks done true.
</details>

### Predict the output 3

<!-- source-file: solutions/ch05/examples/iteration-3/run.js -->
~~~js
const account = { id: "ac-1", currency: "USD" };
console.log([...Object.keys(account)].join(","));
~~~

<details><summary>Answer and reasoning</summary>

id,currency. Object.keys returns an array of enumerable own string keys. Spread then consumes that array's iterable values.
</details>

<!-- source-file: solutions/ch05/examples/iteration-experiment/run.js -->
~~~js
const range = {
  *[Symbol.iterator]() {
    yield 2;
    yield 4;
    yield 6;
  },
};
console.log([...range].join(","));
~~~

Expected output

~~~text
2,4,6
~~~

Why it works this way: the protocol lets built-ins consume custom data without knowing its storage. Generators provide stateful iteration using normal control flow and suspended frames.

> **Common misconception** Every object is iterable. Plain objects usually are not unless they implement Symbol.iterator.

> **Interview Question** What distinguishes an iterable from an iterator? **Model answer** An iterable can produce an iterator. An iterator implements next and carries iteration progress.

> **Interview Question** When use a generator? **Model answer** When values can be produced lazily with readable stateful control flow, such as pages or batches.

> **Interview Question** What does for...in enumerate? **Model answer** Enumerable string property keys, including inherited enumerable properties. It is not the array value protocol.

### Task: paged generator

Write a generator that yields fixed-size groups from an array. Requirements: preserve order and do not mutate input. Hint: a generator can yield a copied slice each cycle. Difficulty: Medium. Reference: [Chapter 05 iterator task](../../solutions/ch05/tasks/iterators.md).

## Unicode and strings

JavaScript strings are sequences of UTF-16 code units. A code point can use one code unit or a surrogate pair. A grapheme cluster is a user-perceived character and may include multiple code points, such as a base letter plus combining mark or an emoji sequence. Intl.Segmenter can segment grapheme clusters. Unicode normalization makes canonically equivalent sequences comparable under a chosen normalization form.

~~~text
string storage: UTF-16 code units
            ├── one or two units can encode a code point
            └── several code points can form one grapheme cluster
woman + ZWJ + laptop = multiple code points, one displayed grapheme
~~~

### Predict the output 1

<!-- source-file: solutions/ch05/examples/unicode-1/run.js -->
~~~js
const symbol = "💳";
console.log(symbol.length, [...symbol].length);
~~~

<details><summary>Answer and reasoning</summary>

2 and 1. length counts UTF-16 code units. String iteration yields code points, and the card emoji is one code point encoded by a surrogate pair.
</details>

### Predict the output 2

<!-- source-file: solutions/ch05/examples/unicode-2/run.js -->
~~~js
const composed = "é";
const decomposed = "é";
console.log(composed === decomposed, composed.normalize("NFC") === decomposed.normalize("NFC"));
~~~

<details><summary>Answer and reasoning</summary>

false, then true. The first string uses a precomposed code point. The second uses e plus a combining acute accent. NFC normalizes them to the same canonical representation.
</details>

### Predict the output 3

<!-- source-file: solutions/ch05/examples/unicode-3/run.js -->
~~~js
const text = "👩‍💻";
const segmenter = new Intl.Segmenter("en", { granularity: "grapheme" });
console.log([...text].length, [...segmenter.segment(text)].length);
~~~

<details><summary>Answer and reasoning</summary>

3 and 1. Code-point iteration sees the person, zero-width joiner, and laptop. Grapheme segmentation treats the joined display as one user-perceived unit.
</details>

<!-- source-file: solutions/ch05/examples/unicode-experiment/run.js -->
~~~js
const text = "A👩‍💻é";
const segmenter = new Intl.Segmenter("en", { granularity: "grapheme" });
console.log(text.length, [...text].length, [...segmenter.segment(text)].length);
~~~

Expected output

~~~text
8 6 3
~~~

> **Common misconception** string length counts visible characters. It counts UTF-16 code units.

> **Interview Question** What are the three relevant text units? **Model answer** UTF-16 code units are storage units, code points are Unicode scalar values, and grapheme clusters approximate user-perceived characters.

> **Interview Question** Why normalize text before comparison? **Model answer** The same visual text can have different valid code-point sequences. A chosen normalization form makes canonically equivalent text compare consistently.

### Task: user-visible character count

Count grapheme clusters in user-entered labels and normalize to NFC for a comparison key. Do not rewrite the displayed original. Hint: keep display text and comparison key as distinct values. Difficulty: Medium. Reference: [Chapter 05 Unicode task](../../solutions/ch05/tasks/unicode.md).

## Dates, regular expressions, and JSON

Date stores a time value in milliseconds from the Unix epoch. A date-only string and a timestamp may be interpreted differently by parsing rules and local display. Use explicit UTC or a named IANA timezone for business rules. Intl.DateTimeFormat formats for a requested locale/timezone. Temporal is the modern proposal and availability depends on the runtime; check current Node docs before relying on it.

Regular expressions can express useful validation, but nested ambiguous repetition can cause catastrophic backtracking on hostile input. Bound input length and choose a safe pattern. Named capture groups make extraction clearer. JSON has replacer and reviver hooks, but JSON does not represent BigInt. Serialize exact integers as decimal strings.

~~~js
const instant = new Date("2025-01-01T00:00:00.000Z");
const formatted = new Intl.DateTimeFormat("en-GB", { timeZone: "UTC", dateStyle: "short" }).format(instant);
const groups = /^(?<currency>[A-Z]{3})-(?<digits>[0-9]+)$/.exec("USD-250");
console.log(formatted, groups?.groups?.currency, groups?.groups?.digits);
~~~

Expected output

~~~text
01/01/2025 USD 250
~~~

### Task: safe reference parser

Parse an external transaction reference with a bounded length and named groups. Reject malformed or excessively long values before running a complex expression. Hint: prefer a simple anchored pattern with bounded quantifiers. Difficulty: Hard. Reference: [Chapter 05 tasks](../../solutions/ch05/tasks/json-regex-date.md).

## Chapter project: Text analytics CLI

Build a CLI that reads supplied text, counts grapheme clusters, normalizes a comparison form, extracts valid transaction IDs with a safe regex, and emits JSON. It must document timezone handling for an optional timestamp. Use node:test, accept input via stdin, and avoid loading an unbounded stream without a configured maximum.

~~~text
ch05-text-analytics/
├── package.json
├── README.md
├── src/analyze.js
├── src/cli.js
└── test/analyze.test.js
~~~

- package.json defines ESM and scripts only.
- README.md documents input limits, Unicode units, and CLI options.
- src/analyze.js exports analyzeText(text) and parseReference(value). It owns normalization and safe parsing, not process I/O.
- src/cli.js exports main(argv) and manages bounded stdin and JSON output.
- test/analyze.test.js covers grapheme clusters, normalization, valid/invalid references, and length limits.

Build guide: define the input limit; segment graphemes; keep normalized comparison separate from original; parse with a bounded regex; write deterministic JSON; test Unicode and adversarial inputs. Acceptance: npm test passes and the CLI reports three graphemes for A👩‍💻é. Stretch goals: add locale-aware word segmentation; report timestamps in explicit timezone; stream line-delimited JSON with backpressure. Reference: [solutions/ch05/project](../../solutions/ch05/project/README.md).

## Recap

- Array methods differ in mutation and comparison behavior.
- map passes index as the callback's second argument.
- Iterables create iterators; iterators expose next.
- Generators create lazy iterators.
- Strings use UTF-16 code units, not visible-character counts.
- Normalize text for comparison and use grapheme segmentation for user-facing counts.
- Specify timezones, bound regex inputs, and serialize BigInt as strings.

## Self-check quiz

1. Predict the default sort puzzle.
2. Why can parseInt passed directly to map produce NaN?
3. What is the difference between iterable and iterator?
4. Why can a displayed emoji have length greater than one?
5. What timezone should a backend use for an instant comparison?

<details><summary>Answers</summary>

1. 7,80,9 because default sort compares string forms.
2. map passes the numeric index as parseInt's radix argument.
3. An iterable creates an iterator. An iterator advances through values using next.
4. It can use a surrogate pair or combine multiple code points into one grapheme cluster.
5. Compare instants in UTC, and apply business-local rules using an explicit named timezone.
</details>

## Further reading

- [MDN: Iteration protocols](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Iteration_protocols)
- [MDN: Intl.Segmenter](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Intl/Segmenter)
- [ECMAScript specification](https://tc39.es/ecma262/) — search GetIterator and StringIteratorNext.
- [javascript.info: Iterables](https://javascript.info/iterable)
- [Node.js Intl support](https://nodejs.org/api/intl.html)
- [Node.js Date](https://nodejs.org/api/globals.html#class-date)
