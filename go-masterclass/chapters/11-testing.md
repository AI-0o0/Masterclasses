# Chapter 11 — Testing

## Title and overview

A test is executable evidence for a behavior that matters to a caller. Go's testing package favors small tests, plain functions, and the standard library. Good tests make failures easy to understand, avoid dependence on timing or network services, and exercise behavior at package boundaries. This chapter covers table-driven tests, subtests, helpers, fakes, HTTP tests, benchmarks, fuzzing, coverage, golden files, integration tests, and Testcontainers.

## Learning objectives

After this chapter you can:

- Write focused tests with testing.T, subtests, and table-driven cases.
- Build test helpers that report the right source location and clean up resources.
- Choose between a fake, a mock, and a real local test server.
- Test HTTP handlers and clients with httptest.
- Write benchmarks and fuzz targets, and interpret coverage without treating it as proof.
- Use golden files for stable, readable output regression tests.
- Run PostgreSQL integration tests with Testcontainers when Docker is available.

## Concepts

### 1. Tests, table cases, and subtests

A test is a function named TestX in a file ending with _test.go. It receives a pointer to testing.T. Fatal stops the current test; Error records failure and lets the test continue. Table-driven tests describe related inputs and expected outputs as data, then run each case as a named subtest. This structure makes edge cases visible and lets a developer run one case with a test-name filter.

~~~go
package main

import (
	"errors"
	"strconv"
	"testing"
)

var errInvalidCents = errors.New("invalid cents")

func parseCents(input string) (int64, error) {
	value, err := strconv.ParseInt(input, 10, 64)
	if err != nil || value < 0 {
		return 0, errInvalidCents
	}
	return value, nil
}

func TestParseCents(t *testing.T) {
	tests := []struct { name, input string; want int64; wantErr bool }{
		{name: "valid", input: "425", want: 425},
		{name: "zero", input: "0", want: 0},
		{name: "negative", input: "-1", wantErr: true},
		{name: "text", input: "four", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCents(tt.input)
			if (err != nil) != tt.wantErr { t.Fatalf("error = %v, wantErr %v", err, tt.wantErr) }
			if err == nil && got != tt.want { t.Fatalf("parseCents(%q) = %d, want %d", tt.input, got, tt.want) }
		})
	}
}
~~~

Expected output from go test -v:

~~~text
=== RUN   TestParseCents
=== RUN   TestParseCents/valid
=== RUN   TestParseCents/zero
=== RUN   TestParseCents/negative
=== RUN   TestParseCents/text
--- PASS: TestParseCents
PASS
~~~

Subtest output includes package path and timing in a real run; those lines are omitted here. The test checks both the value and error state. It does not compare error text, because the error category is the contract.

> **Non-idiomatic:** Write one giant test with many unrelated assertions and fail at the first unexpected value without naming the case.
>
> **Idiomatic:** Give each behavior a focused test and use table subtests when cases share one assertion pattern.

> **Why Go does it this way:** Tests are ordinary Go code compiled into test binaries, so the language and tools stay familiar and dependencies stay optional.

> **Common mistakes:** Testing only happy paths; hiding case names; comparing errors by text; continuing after a broken setup; copying test state between parallel subtests.

> **Idiomatic way:** Name the behavior, make each failure explain expected versus actual, and keep each test independent.

#### Mid-chapter task 1 — Add boundary cases

**Description:** Expand an invoice amount parser test table.

**Requirements:** Cover zero, the largest supported value, overflow text, whitespace, and negative input. Use named subtests and errors.Is for the stable invalid-input sentinel. Do not assert the entire error string.

**Example input/output:** Parsing 2500 succeeds with 2500; parsing -1 matches ErrInvalidAmount.

**Hint:** Keep parsing and test comparison separate. strconv.ParseInt reports overflow as an error.

**Difficulty:** Easy.

**Reference:** [Task 1 solution](../solutions/ch11/task01/README.md).

### 2. Helpers, fakes, mocks, and assertions

A test helper removes repeated setup while keeping failures readable. Call t.Helper at the top so a failure points to the caller. Use t.Cleanup for cleanup that must happen on every exit path. A fake is a small working implementation used to control behavior, often by implementing a narrow interface. A mock usually records calls or checks interaction expectations. Prefer a fake when behavior matters more than exact call choreography.

The standard library provides all assertions needed through if statements and testing methods. Libraries such as testify can reduce repeated assertions, but they add a dependency and should not make tests obscure. Avoid asserting every call to an implementation detail when the externally visible result is enough.

~~~go
package main

import (
	"context"
	"errors"
	"testing"
)

type inventory interface { Available(context.Context, string) (int, error) }
type fakeInventory struct { quantity int; err error }
func (fake fakeInventory) Available(context.Context, string) (int, error) { return fake.quantity, fake.err }

func requireAvailable(t *testing.T, stock inventory, sku string, want int) {
	t.Helper()
	got, err := stock.Available(context.Background(), sku)
	if err != nil { t.Fatal(err) }
	if got != want { t.Fatalf("available = %d, want %d", got, want) }
}

func canReserve(ctx context.Context, stock inventory, sku string, requested int) (bool, error) {
	available, err := stock.Available(ctx, sku)
	if err != nil { return false, err }
	return available >= requested, nil
}

func TestCanReserveWithFake(t *testing.T) {
	ok, err := canReserve(context.Background(), fakeInventory{quantity: 8}, "SKU-81", 3)
	if err != nil { t.Fatal(err) }
	if !ok { t.Fatal("expected reservation to be possible") }
	requireAvailable(t, fakeInventory{quantity: 8}, "SKU-81", 8)
	if _, err := canReserve(context.Background(), fakeInventory{err: errors.New("inventory offline")}, "SKU-81", 1); err == nil {
		t.Fatal("expected inventory error")
	}
}
~~~

Expected output from go test:

~~~text
ok
~~~

The concrete fake is safe to reuse because it has no hidden mutable state. A test double should be smaller than the production system it replaces. If the interface has many methods, split it around the operation the caller needs.

> **Tip:** Add an interface at the consumer boundary when it makes a real dependency replaceable. Do not create one-method interfaces solely to mock a concrete type that is already cheap and deterministic.

> **Common mistakes:** Recreating a full database in a fake; checking call order instead of behavior; making tests pass by weakening the production API; treating a mock expectation as proof of a side effect.

> **Idiomatic way:** Prefer a fake for a stable collaborator contract, a local real service for integration behavior, and a mock only when an interaction itself is the contract.

#### Mid-chapter task 2 — Test a failure path

**Description:** Test an order reservation service with a fake inventory dependency.

**Requirements:** Cover enough stock, insufficient stock, and dependency failure. Preserve the dependency error with wrapping. Do not introduce a mocking framework.

**Example input/output:** Requesting 5 units from availability 3 returns a business rejection; a fake database error remains discoverable with errors.Is.

**Hint:** Give the fake explicit result fields and keep it scoped to the test package.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch11/task02/README.md).

### 3. HTTP tests with httptest

httptest can start an in-process HTTP server or record a handler request without opening a public port. Test a handler through HTTP when middleware, headers, JSON, or routing are part of the behavior. A direct handler call is simpler for a small unit-level response. For client code, an httptest.Server gives a real local URL and a controllable server. Always close the server with defer or cleanup.

~~~go
package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ready"))
}

func TestHealthHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()
	healthHandler(recorder, request)
	response := recorder.Result()
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK { t.Fatalf("status = %d", response.StatusCode) }
	if got := response.Header.Get("Content-Type"); got != "text/plain; charset=utf-8" { t.Fatalf("content type = %q", got) }
	if got := recorder.Body.String(); got != "ready" { t.Fatalf("body = %q", got) }
}
~~~

Expected output from go test:

~~~text
ok
~~~

The response body is closed even though httptest keeps it in memory. That habit matters when the same code is used against a real transport.

> **Common mistakes:** Calling an external service from a unit test; sharing one mutable server across parallel tests; forgetting that response bodies must be closed; testing only a helper while ignoring routing and middleware.

> **Idiomatic way:** Use an in-process handler for handler behavior and a local test server for the HTTP client contract.

#### Mid-chapter task 3 — Exercise an HTTP failure with httptest

**Description:** Test an order client against a local handler that can return success, a server error, or a delayed response.

**Requirements:** Use httptest.Server, close it reliably, set a request deadline, and assert status and error behavior. Do not contact a public host or use sleeps as the only synchronization mechanism.

**Example input/output:** A handler returning 503 is reported as an HTTP failure and the test remains deterministic.

**Hint:** Route behavior by request path and use request contexts for cancellation.

**Difficulty:** Medium.

**Reference:** [Task 3 solution](../solutions/ch11/task03/README.md).

### 4. Benchmarks, fuzzing, and coverage

A benchmark measures a repeated operation. Reset or prepare state outside the timed loop when setup is not part of the operation. Report allocations when they matter. Run a benchmark multiple times and compare with benchstat; a single number is not reliable evidence of an improvement. Fuzzing generates inputs and searches for panics or invariant violations. Seed the fuzz target with known edge cases. Fuzz tests can run in ordinary test mode on their seed corpus, then explore mutations with go test -fuzz.

~~~go
package main

import (
	"errors"
	"strconv"
	"testing"
)

var errInvalidCents = errors.New("invalid cents")

func parseCents(input string) (int64, error) {
	value, err := strconv.ParseInt(input, 10, 64)
	if err != nil || value < 0 { return 0, errInvalidCents }
	return value, nil
}

func FuzzParseCents(f *testing.F) {
	for _, seed := range []string{"0", "125", "-1", "9223372036854775808"} { f.Add(seed) }
	f.Fuzz(func(t *testing.T, input string) {
		value, err := parseCents(input)
		if err != nil { return }
		canonical := strconv.FormatInt(value, 10)
		again, err := parseCents(canonical)
		if err != nil || again != value { t.Fatalf("canonical round trip failed for %q", input) }
	})
}
~~~

Expected output from go test:

~~~text
ok
~~~

A real benchmark prints ns/op and optionally B/op and allocs/op; values vary by hardware. Coverage identifies which statements were executed. It does not tell whether assertions were meaningful or cases were correct. Use coverage to find neglected paths, then add tests for behavior rather than chasing a percentage.

~~~bash
go test ./...
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
go test -run=^$ -bench=ParseCents -benchmem ./...
go test -fuzz=FuzzParseCents -fuzztime=20s ./...
~~~

Run each line from the module root. Fuzzing can consume substantial CPU, so use a bounded duration locally and a brief seed-corpus test in ordinary CI.

### 5. Golden files and integration tests

A golden file stores stable, human-readable output expected from a formatter, renderer, or serializer. Keep update behavior explicit and opt-in, such as a test flag or environment variable. Review golden changes like code; do not blindly rewrite them after a failure. Golden tests are brittle if they include nondeterministic timestamps, map iteration order, machine paths, or random identifiers.

Integration tests verify multiple real components together, such as SQL repositories against PostgreSQL. Use a disposable database and apply the same migrations as the application. Testcontainers can start and remove a container as part of a test, giving repeatable isolation. It requires a compatible container runtime and image access, so gate it separately from fast unit tests in environments without Docker.

~~~go
package integration

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestDisposablePostgres(t *testing.T) {
	if os.Getenv("RUN_TESTCONTAINERS") != "1" {
		t.Skip("set RUN_TESTCONTAINERS=1 to run Docker integration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	container, err := testcontainers.Run(ctx, "postgres:16-alpine",
		testcontainers.WithEnv(map[string]string{"POSTGRES_USER": "course", "POSTGRES_PASSWORD": "course-test", "POSTGRES_DB": "course_test"}),
		testcontainers.WithExposedPorts("5432/tcp"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(75*time.Second)),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			t.Errorf("terminate PostgreSQL: %v", err)
		}
	})
	code, output, err := container.Exec(ctx, []string{"psql", "-U", "course", "-d", "course_test", "-Atc", "select 6 * 7"}, tcexec.Multiplexed())
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Fatalf("psql exit code = %d", code)
	}
	result, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(result)) != "42" {
		t.Fatalf("query output = %q", result)
	}
}
~~~

Expected output with Docker available and RUN_TESTCONTAINERS=1:

~~~text
PASS
~~~

The test checks a disposable service with a bounded startup deadline, waits for readiness instead of sleeping, and terminates the container through cleanup. In a restricted environment the test is skipped unless explicitly enabled. Testcontainers is an integration tool, not a replacement for fast unit tests.

> **Warning:** A Docker daemon can be reachable while image pulls are blocked or unavailable. Report that integration run as unverified if the image cannot be fetched; do not pretend a skipped test passed against PostgreSQL.

## Chapter project — Currency and rounding library

### Overview and learning goals

Build a small currency library that parses decimal text without floating point, adds compatible amounts safely, calculates a tax amount with a documented rounding rule, and renders stable reports. It reinforces table tests, errors, boundary cases, fuzzing, benchmarks, and golden files.

### Functional requirements

1. Support USD and EUR with two minor-unit digits, and JPY with zero.
2. Parse signed decimal text exactly; reject excess fractional digits, exponent notation, whitespace, unknown currencies, and int64 overflow.
3. Represent amounts as signed integer minor units and expose no mutable representation.
4. Add only amounts with the same currency and detect int64 overflow.
5. Calculate a non-negative basis-point tax using round-half-to-even and reject negative rates.
6. Format values deterministically without floating-point conversions.
7. Render a sorted text report whose output is checked against a golden fixture.
8. Include table tests, subtests, a fuzz target, and a benchmark.

### Non-functional requirements

- Use only the standard library in the project module.
- Preserve errors through wrapping and test with errors.Is/errors.As where appropriate.
- Do not put current time, random values, or unstable map order in the golden file.
- Keep parsing and arithmetic free of global mutable state.
- Test negative amounts and arithmetic near int64 boundaries.

### File structure

~~~text
ch11-currency/
├── go.mod
├── README.md
├── money.go
├── money_test.go
├── money_fuzz_test.go
├── money_benchmark_test.go
└── testdata/
    └── report.golden
~~~

### File-by-file description

- go.mod declares example.com/masterclass/currency and Go 1.23 with no third-party dependency. It must not require floating-point currency libraries.
- README.md documents supported currency scales, rounding, commands, and golden update review. It must not promise exchange-rate conversion.
- money.go defines Currency, Money, Parse, New, Add, Tax, Format, and Report. It must not expose mutable fields or use float64.
- money_test.go contains table-driven unit tests, helpers, and golden comparison. It must not depend on the machine locale or current time.
- money_fuzz_test.go contains FuzzParseRoundTrip and seeds valid/invalid strings. It must not assume fuzz input is valid.
- money_benchmark_test.go benchmarks parsing and formatting with setup outside timed loops. It must not assert a timing threshold.
- testdata/report.golden contains the reviewed stable report output. It must not contain generated machine paths or timestamps.

### Step-by-step build guide

1. Define a Currency type and a private scale lookup for USD, EUR, and JPY.
2. Define Money with private currency and minor-unit fields. Expose read-only accessors and a validating constructor.
3. Parse a sign, whole-number digits, and optional fractional digits. Validate the scale before building minor units; detect overflow before multiplying.
4. Implement Add with a currency equality check and signed overflow guards.
5. Implement Tax with math/big.Int for the intermediate product. Divide by 10000 and use the remainder to implement ties-to-even, then check the rounded result fits int64.
6. Implement Format without float64. Handle MinInt64 safely, using math/big or unsigned magnitude arithmetic.
7. Implement Report by sorting a copied slice and writing one formatted money value per line.
8. Add table cases, fuzz seeds, and benchmark. Compare report output with testdata/report.golden.
9. Run go test, go test -race, go test -cover, and the bounded fuzz command.

### Acceptance criteria

- go test ./..., go vet ./..., and go test -race ./... pass.
- USD 12.34 parses to 1234 minor units; JPY 1200 parses to 1200.
- USD 1.005 is rejected because USD accepts only two fractional digits.
- Adding USD and EUR returns a currency mismatch error.
- Tax at 500 basis points uses ties-to-even at exact half-minor-unit cases.
- FuzzParseRoundTrip finds no panic and every successful parse round-trips to the same value.
- The report test matches the checked-in golden file.

### Stretch goals

- Add KWD with three minor-unit digits.
- Add a JSON marshaler that emits currency and decimal text without floats.
- Add property tests that compare Tax against a big.Int reference implementation.

**Reference solution:** [Currency library reference](../solutions/ch11/project/README.md).

## Recap

- Tests should describe caller-visible behavior and isolate independent cases.
- Table-driven subtests make boundary behavior easy to scan and run.
- Helpers should call t.Helper and register cleanup with t.Cleanup.
- Use small fakes where a dependency contract is relevant; avoid unnecessary mocks.
- httptest covers HTTP behavior without a public network.
- Benchmarks measure repeatable work; fuzzing probes a larger input space.
- Coverage is a navigation aid, not proof of correctness.
- Golden files are useful only when output is deterministic and reviewed.
- Testcontainers supports real service integration when Docker is available.

## Self-check quiz

1. Why should table-driven cases have meaningful names?
2. What does t.Helper change when a helper fails?
3. When is httptest preferable to calling an external URL?
4. Does 100% statement coverage prove a function is correct?
5. Why gate Testcontainers tests separately from unit tests?

<details>
<summary>Answers</summary>

1. They identify the failing behavior and allow targeted execution.
2. It reports the failure location at the helper's caller rather than inside the helper.
3. When testing local handler or client HTTP behavior reproducibly without public network dependence.
4. No. It shows execution, not whether assertions capture the intended contract.
5. They require a compatible container runtime, image availability, and more time than unit tests.

</details>

## Further reading

- [Go testing package](https://pkg.go.dev/testing)
- [Go fuzzing](https://go.dev/doc/security/fuzz/)
- [Go coverage](https://go.dev/blog/cover)
- [httptest package](https://pkg.go.dev/net/http/httptest)
- [Testcontainers for Go](https://golang.testcontainers.org/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Go Proverbs](https://go-proverbs.github.io/)

