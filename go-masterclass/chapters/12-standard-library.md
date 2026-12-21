# Chapter 12 — Standard Library Essentials

## Title and overview

The Go standard library covers most daily application work without extra dependencies. Knowing its contracts prevents avoidable bugs around partial reads, JSON boundaries, time, logging, flags, sorting, and embedded assets. This chapter practices the packages that appear in command-line tools and backend services, then combines them in a CSV-to-report CLI.

## Learning objectives

After this chapter you can:

- Read and write streams with io and bufio while handling errors and size limits.
- Decode JSON strictly and implement custom JSON marshaling when the wire format needs it.
- Work with time zones and understand time.Time equality and monotonic clock behavior.
- Use structured slog logging and flag parsing at process boundaries.
- Use regexp, slices, and maps with deterministic output.
- Embed static files into a binary with go:embed.
- Build a CSV input and JSON or text output report command with only the standard library.

## Concepts

### 1. io, bufio, and os

io.Reader and io.Writer are small streaming contracts. A reader may return data and an error together; code must process the data before acting on a non-nil error. io.Copy handles repeated reads and writes. bufio adds buffering and convenient scanning, while os exposes files, environment, standard streams, and filesystem operations. Scanner has a default maximum token size, so configure it or use a Reader when lines may be large. Limit untrusted input explicitly.

~~~go
package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func main() {
	input := strings.NewReader("ledger\nauth\n")
	limited := io.LimitReader(input, 1024)
	scanner := bufio.NewScanner(limited)
	for scanner.Scan() { fmt.Println("service:", scanner.Text()) }
	if err := scanner.Err(); err != nil { fmt.Println("read error:", err) }
}
~~~

Expected output:

~~~text
service: ledger
service: auth
~~~

A byte limit protects the consumer from unbounded input, but a line scanner also needs a maximum token size if one line can be hostile. File opening belongs at the process boundary; pass an io.Reader into domain logic so tests can use strings.Reader or bytes.Buffer.

> **Non-idiomatic:** Read an entire untrusted file with os.ReadFile and hope it stays small.
>
> **Idiomatic:** Stream with io.Reader, apply an explicit size bound, and close files at the layer that opens them.

> **Why Go does it this way:** Interfaces such as io.Reader let production files, network bodies, and in-memory test fixtures share the same code.

> **Common mistakes:** Ignoring scanner.Err; assuming one Read fills a buffer; forgetting to close a file; using Scanner without considering its token limit.

> **Idiomatic way:** Handle errors at the operation boundary, use io.Copy for streaming, and document input-size limits.

#### Mid-chapter task 1 — Bound a CSV import

**Description:** Read newline-delimited order records from a stream with a configured maximum line length.

**Requirements:** Reject an invalid limit, stop when context is canceled, report the line number for a malformed record, and never read beyond the configured byte budget. Use a reader interface so tests can pass strings.NewReader.

**Example input/output:** Two valid lines produce two records; a 20-byte line with a 10-byte maximum returns a clear size error.

**Hint:** Scanner.Buffer controls token capacity; io.LimitReader limits total bytes, which is a different bound.

**Difficulty:** Medium.

**Reference:** [Task 1 solution](../solutions/ch12/task01/README.md).

### 2. JSON and custom marshalers

encoding/json maps JSON objects to structs, maps, slices, and scalar types. By default, unknown object fields are ignored and trailing JSON values may remain unread. The example implements a custom marshaler and a strict decoder that rejects unknown fields and trailing values. At trust boundaries, use Decoder.DisallowUnknownFields and verify the stream ends after one value. Use custom MarshalJSON or UnmarshalJSON when a type's public wire representation should differ from its internal fields. Keep custom methods strict, deterministic, and free of hidden I/O.

~~~go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Money struct { Currency string; Minor int64 }
type TransferRequest struct { Destination string; AmountCents int64 }

func (money Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{"currency": money.Currency, "minor": money.Minor})
}

func decodeRequest(input string) (TransferRequest, error) {
	decoder := json.NewDecoder(strings.NewReader(input))
	decoder.DisallowUnknownFields()
	var request TransferRequest
	if err := decoder.Decode(&request); err != nil { return TransferRequest{}, err }
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil { return TransferRequest{}, errors.New("multiple JSON values") }
		return TransferRequest{}, err
	}
	return request, nil
}

func main() {
	encoded, err := json.Marshal(Money{Currency: "USD", Minor: 1250})
	if err != nil { panic(err) }
	fmt.Println(string(encoded))
	request, err := decodeRequest("{\"Destination\":\"acct-1\",\"AmountCents\":100}")
	if err != nil { panic(err) }
	fmt.Println("request accepted:", request.Destination, request.AmountCents)
}
~~~

Expected output:

~~~text
{"currency":"USD","minor":1250}
request accepted: acct-1 100
~~~

The custom method explicitly chooses field names and prevents internal field names from becoming an accidental API. A map is convenient here; for high-volume code, use a private wire struct with JSON tags to avoid map construction. Never represent money as float64.

> **Common mistakes:** Decoding partial input and accepting trailing values; silently ignoring unknown fields on security-sensitive requests; confusing JSON null with an omitted field; leaking internal fields into a response.

> **Idiomatic way:** Define a wire contract, validate after decoding, and keep marshal methods deterministic and side-effect free.

#### Mid-chapter task 2 — Make an API decoder strict

**Description:** Decode a transfer request with amount cents and destination account fields.

**Requirements:** Reject unknown keys, malformed JSON, and trailing values. Distinguish a missing required field from an integer zero when zero is invalid. Do not use float64 for the amount.

**Example input/output:** A request with an unexpected admin field is rejected instead of silently accepted.

**Hint:** Use json.Decoder, DisallowUnknownFields, and a second decode to confirm EOF.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch12/task02/README.md).

### 3. Time, zones, and monotonic readings

time.Time represents an instant and may also carry a location and monotonic clock reading. Use Equal to compare instants. The == operator compares the full representation, including location and monotonic data, so it may be false for two values representing the same instant. Use UTC or a specified business location for storage and presentation. A date in a named zone can have a different offset across daylight-saving transitions. Store timestamps with an explicit policy; never assume every day is exactly 24 hours.

~~~go
package main

import (
	"fmt"
	"time"
)

func main() {
	instant, err := time.Parse(time.RFC3339, "2026-01-15T12:00:00Z")
	if err != nil { panic(err) }
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil { panic(err) }
	fmt.Println(instant.In(newYork).Format("2006-01-02 15:04 MST"))
	captured := time.Now()
	withoutMonotonic := captured.Round(0)
	fmt.Println("same instant:", captured.Equal(withoutMonotonic))
	fmt.Println("same representation:", captured == withoutMonotonic)
}
~~~

Expected output on the course date:

~~~text
2026-01-15 07:00 EST
same instant: true
same representation: false
~~~

The first line uses the IANA time-zone database. If the system lacks zone data, add time/tzdata to the binary or install a system database. The monotonic comparison is stable because Round(0) strips the monotonic reading while preserving the wall-clock instant. For persisted timestamps, monotonic readings are not serialized.

> **Warning:** Do not use time.Sleep in tests to wait for asynchronous behavior. Coordinate with a channel, condition, or explicit completion signal.

> **Idiomatic way:** Compare instants with Time.Equal, select the business location intentionally, and use deadlines for elapsed-time work.

#### Mid-chapter task 3 — Validate a service identifier

**Description:** Normalize and validate a service name before producing a report.

**Requirements:** Trim surrounding space, accept only ASCII letters, digits, hyphen, and underscore, and reject an empty result. Use regexp only when it clarifies the rule. Sort all map-derived output before rendering.

**Example input/output:** " Ledger_API " normalizes to "Ledger_API"; "ledger/api" is rejected.

**Hint:** Compile a package-level regular expression once. Slices.SortFunc can sort a copied result slice without changing caller input.

**Difficulty:** Easy.

**Reference:** [Task 3 solution](../solutions/ch12/task03/README.md).

### 4. slog, flag, regexp, slices, and maps

log/slog records structured key-value attributes instead of requiring log parsing from prose. Use stable, bounded fields such as request ID, operation, and status class. Do not log secrets, access tokens, or entire payment payloads. flag supports simple process-level options; parse flags once at main and pass the chosen configuration into the application. regexp is best for a recognizable text rule, not a replacement for a parser. sort and slices provide ordering helpers, while maps provides clone, copy, and equality operations. Map iteration remains unspecified and output must be sorted when determinism matters.

~~~go
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log/slog"
)

func main() {
	flags := flag.NewFlagSet("report", flag.ContinueOnError)
	service := flags.String("service", "ledger", "service name")
	if err := flags.Parse([]string{"-service", "ledger"}); err != nil { panic(err) }
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, &slog.HandlerOptions{ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
		if attr.Key == slog.TimeKey { return slog.Attr{} }
		return attr
	}}))
	logger.Info("request accepted", "request_id", "req-81", "amount_cents", 900, "service", *service)
	fmt.Print(output.String())
}
~~~

Expected output:

~~~text
{"level":"INFO","msg":"request accepted","request_id":"req-81","amount_cents":900,"service":"ledger"}
~~~

Structured logging makes fields queryable. Removing the generated time attribute keeps this example deterministic; production logs should normally retain timestamps. Configure one logger at startup and pass it to components that need it.

~~~go
package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
)

func main() {
	validService := regexp.MustCompile("^[a-z][a-z0-9-]{1,30}$")
	services := map[string]int{"ledger": 3, "auth": 5, "billing": 2}
	if !maps.Equal(services, maps.Clone(services)) { panic("map clone changed values") }
	names := make([]string, 0, len(services))
	for name := range services { names = append(names, name) }
	slices.Sort(names)
	if !slices.Contains(names, "ledger") { panic("ledger service missing") }
	index := sort.SearchStrings(names, "billing")
	if index == len(names) || names[index] != "billing" { panic("billing service missing") }
	for _, name := range names { fmt.Println(name, services[name], validService.MatchString(name)) }
}
~~~

Expected output:

~~~text
auth 5 true
billing 2 true
ledger 3 true
~~~

The regular expression is compiled once rather than on every match. The names slice is newly allocated and sorted, so rendering does not rely on map iteration order. If names already live in a slice and the caller needs it preserved, clone before sorting.

### 5. Embed static assets

The embed package places files into the compiled binary. A go:embed directive must appear immediately before a variable declaration and the path is resolved relative to the package source directory. Embedded files are useful for templates, schemas, and default assets that should ship with the executable. They are not a replacement for user configuration that must change after a build.

~~~go
package main

import (
	_ "embed"
	"fmt"
)

//go:embed greeting.txt
var greeting string

func main() { fmt.Print(greeting) }
~~~

Expected output:

~~~text
Ledgerly daily report
~~~

The file is part of the same package directory as the source. Use embed.FS when embedding a directory tree or several files. Avoid embedding secrets or environment-specific credentials.

## Chapter project — JSON and CSV report CLI

### Overview and learning goals

Build a report command that reads a CSV of dated service transactions and emits either JSON or a stable text summary. The project reinforces streaming input, strict validation, integer amount parsing, deterministic sorting, structured errors, flag configuration, and embedded templates.

### Functional requirements

1. Accept an input CSV path or dash for standard input.
2. Require the header date, service, amount_cents in that exact order.
3. Parse date as RFC3339 and amount as signed int64 cents; never use floats.
4. Count rows and calculate total cents and per-service totals with overflow detection.
5. Support JSON and text output formats, with JSON as the default.
6. Sort service names in text output and use stable JSON output.
7. Return non-zero on malformed input, unsupported output format, or read/write error.
8. Include a sample CSV and a reviewed golden summary fixture.

### Non-functional requirements

- Use io.Reader for report logic so tests can use strings.Reader.
- Keep file opening, flags, logging, and exit status in cmd/reporter.
- Embed the text template in the report package.
- Do not log raw customer identifiers or full transaction payloads.
- Test CSV errors, overflow, strict header, stable output, and empty input.

### File structure

~~~text
ch12-reporter/
├── go.mod
├── README.md
├── cmd/
│   └── reporter/
│       └── main.go
└── report/
    ├── report.go
    ├── report.tmpl
    ├── report_test.go
    └── testdata/
        ├── input.csv
        └── summary.golden
~~~

### File-by-file description

- go.mod declares example.com/masterclass/reporter and Go 1.23 without third-party dependencies.
- README.md documents CSV schema, command flags, examples, and expected output; it must not promise that reports are accounting statements.
- cmd/reporter/main.go parses input and format flags, opens the file or chooses stdin, calls report.Generate, writes output, and selects the exit code. It must not implement aggregation.
- report/report.go defines Row, Summary, Generate, and Render, validates data, checks overflow, sorts text rows, and uses the embedded template. It must not read process flags or print.
- report/report.tmpl contains the stable text summary layout. It must not contain runtime-specific paths or secrets.
- report/report_test.go tests CSV validation, counts, overflow, JSON output, and the golden text fixture. It must not depend on filesystem location outside the package testdata directory.
- report/testdata/input.csv contains a small deterministic sample with a header and three rows. It must not contain personal information.
- report/testdata/summary.golden contains expected text output. It must not contain a timestamp or unordered data.

### Step-by-step build guide

1. Define Row and Summary with explicit field types and JSON names using a private wire struct or custom marshaler.
2. Use encoding/csv with FieldsPerRecord set to the expected column count and validate the exact header.
3. Parse RFC3339 timestamps and int64 amount strings. Wrap errors with the row number but do not expose internal stack details.
4. Add amounts using checked integer arithmetic; update per-service totals only after validation succeeds.
5. Embed report.tmpl with go:embed and render a copied, sorted service list.
6. Keep main small: parse flags, open input, call Generate and Render, write output, and log failures once with slog.
7. Add table-driven tests, an empty input case, an overflow case, and a golden comparison.
8. Run go test, go vet, go test -race, and both JSON/text command examples.

### Acceptance criteria

- go build ./..., go vet ./..., and go test -race ./... pass.
- The sample CSV has three valid records and produces the checked-in totals.
- Text output matches the golden fixture byte-for-byte.
- JSON output decodes to the expected Summary values.
- A changed header, malformed date, malformed amount, or overflowing total returns an error.
- The command reads stdin when the input path is dash and does not close os.Stdin.

### Stretch goals

- Add a date-range filter with inclusive UTC boundaries.
- Add a CSV output format with sorted service names.
- Add an embedded JSON schema for downstream consumers.

**Reference solution:** [Report CLI reference](../solutions/ch12/project/README.md).

## Recap

- io.Reader and io.Writer keep application logic testable and streaming.
- Bound untrusted input and check Scanner errors.
- JSON needs an explicit contract and strict decoding at sensitive boundaries.
- Time zones affect wall time; Time.Equal compares instants while == compares representation details too.
- slog is structured; keep fields stable and free of secrets.
- flag belongs at the command boundary.
- Sort map-derived data before producing stable output.
- go:embed packages static assets in the binary and must not contain secrets.

## Self-check quiz

1. What does io.LimitReader limit, and how is that different from Scanner.Buffer?
2. Why might strict JSON decoding be important for an API request?
3. When should Time.Equal be preferred over ==?
4. Why sort names collected from a map before rendering?
5. Which files are appropriate for go:embed, and which should remain runtime configuration?

<details>
<summary>Answers</summary>

1. It limits total bytes read; Scanner.Buffer controls a scanner token's maximum capacity.
2. It can reject unknown fields and reduce ambiguity at a trust boundary.
3. When comparing whether two time.Time values represent the same instant.
4. Map iteration order is unspecified, while sorted output is deterministic.
5. Stable templates, schemas, and default assets are good candidates; secrets and environment-specific values should be runtime configuration.

</details>

## Further reading

- [io package](https://pkg.go.dev/io)
- [encoding/json package](https://pkg.go.dev/encoding/json)
- [time package](https://pkg.go.dev/time)
- [log/slog package](https://pkg.go.dev/log/slog)
- [embed package](https://pkg.go.dev/embed)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Go Proverbs](https://go-proverbs.github.io/)

