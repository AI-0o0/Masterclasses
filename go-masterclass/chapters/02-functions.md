# Chapter 02 — Functions

## Title and overview

Functions are Go's main unit of behavior and a boundary where validation, errors, and resource ownership become clear. This chapter covers signatures, values and closures, and disciplined cleanup and recovery. The project is a configurable pricing calculator for order quotes.

## Learning objectives

After this chapter you can:

- Design functions with multiple results and return errors explicitly.
- Use named results carefully and explain why naked returns often hurt readability.
- Use variadic arguments, function values, and closures without hiding state.
- Defer cleanup safely and reason about LIFO execution and argument evaluation.
- Explain when panic/recover is appropriate and keep recovery at a deliberate boundary.
- Test pricing behavior while separating domain logic from printing.

## Concepts

### 1. Signatures, multiple results, and errors

A function signature makes inputs and outputs visible. A common Go pattern is to return a result followed by an error. Callers check the error before using the result. Return early when an operation fails, and add context where it helps explain what failed. Error wrapping is covered in Chapter 06.

This program parses and validates an order quantity without printing inside the business function.

~~~go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func parseQuantity(raw string) (int, error) {
	quantity, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("parse quantity: %w", err)
	}
	if quantity < 1 || quantity > 100 {
		return 0, errors.New("quantity must be between 1 and 100")
	}
	return quantity, nil
}

func main() {
	quantity, err := parseQuantity("3")
	if err != nil {
		fmt.Println("invalid order:", err)
		return
	}
	fmt.Println("accepted quantity:", quantity)
}
~~~

Expected output:

~~~text
accepted quantity: 3
~~~

The error is a value, not an exceptional jump. The zero result on failure is predictable; callers should not use it when the error is non-nil.

> **Non-idiomatic:** Return a magic negative number to mean invalid input and expect every caller to remember the convention.
>
> **Idiomatic:** Return a result and an error; branch on the error before using the result.

> **Why Go does it this way:** Explicit results make failure visible in control flow and keep library behavior composable.

> **Common mistakes:** Returning a usable-looking result with an error; discarding errors; printing from reusable business functions; deferring cleanup inside a long loop.

> **Idiomatic way:** Validate at the boundary, return early, and keep the success path easy to read.

#### Mid-chapter task 1 — Parse a quote request

**Description:** Parse an order quantity and unit price, stored in integer cents, from strings.

**Requirements:** Implement parseQuoteInput(quantityText, unitCentsText string) (int, int64, error). Accept quantity 1–1000 and unit price 1–10,000,000 cents. Return zero values on failure. Do not print inside the function.

**Example input/output:** Inputs "4", "1299" return 4, 1299, nil; quantity "0" returns an error.

**Hint:** Parse with strconv, then validate ranges. Wrap parse errors with the field name.

**Difficulty:** Easy.

**Reference:** [Task 1 solution](../solutions/ch02/task01/README.md).

### 2. Named results, variadics, and function values

Named results are local variables initialized to their zero values. They can clarify a short signature, and a deferred function can inspect or change them. Naked return omits result expressions; beyond a tiny function, readers must scan the whole body to learn what gets returned. Prefer explicit returns.

A variadic parameter (...T) accepts zero or more values and is a slice inside the function. It must be the final parameter. Pass an existing slice with the expansion syntax. Functions are values too: assign, pass, or return them. This supports small policies without prematurely creating a large interface.

~~~go
package main

import "fmt"

type DiscountRule func(subtotalCents int64) int64

func totalCents(unitCents int64, quantities ...int) (total int64) {
	for _, quantity := range quantities {
		if quantity > 0 {
			total += unitCents * int64(quantity)
		}
	}
	return total
}

func quote(subtotal int64, discount DiscountRule) int64 {
	if discount == nil {
		return subtotal
	}
	return subtotal - discount(subtotal)
}

func main() {
	orders := []int{2, 3}
	subtotal := totalCents(500, orders...)
	weekend := func(cents int64) int64 { return cents / 10 }
	fmt.Println("subtotal cents:", subtotal)
	fmt.Println("after discount cents:", quote(subtotal, weekend))
}
~~~

Expected output:

~~~text
subtotal cents: 2500
after discount cents: 2250
~~~

The named function type gives the callback a domain role. The nil check makes optional behavior explicit. The arithmetic is small and unchecked for teaching; production code needs bounds and checked arithmetic.

> **Warning:** Named results can become a hidden communication channel between a function and its deferred calls. Use them only when they help.

> **Common mistakes:** Treating variadic arguments as a fixed array; passing a slice without expansion; calling a nil function; creating a callback framework before there are multiple real policies.

> **Idiomatic way:** Use variadics for natural zero-or-more calls. Name a function type when its callback has domain meaning. Keep helpers simple.

#### Mid-chapter task 2 — Tiered discount closure

**Description:** Build a closure applying a discount after a configurable subtotal threshold.

**Requirements:** Implement a constructor returning (func(int64) int64, error). Accept a threshold and rate in basis points (100 = 1%). Return zero discount below threshold. Reject invalid settings and avoid floating-point arithmetic. Restrict inputs so multiplication cannot overflow, or check it.

**Example input/output:** Threshold 10,000 cents and 500 basis points gives 500 cents discount for 10,000 and zero for 9,999.

**Hint:** The returned function captures validated settings; basis-point calculation is subtotal * rate / 10,000.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch02/task02/README.md).

### 3. Closures and captured state

A closure is a function value that refers to variables in its surrounding lexical scope. Captured state can help with sequence generation, request-scoped policy, or a test fake. Repeated calls observe mutations. An unsynchronized closure shared across goroutines can race; concurrency comes in Chapter 09.

~~~go
package main

import "fmt"

func nextInvoiceNumber(prefix string, start int) func() string {
	next := start
	return func() string {
		number := fmt.Sprintf("%s-%04d", prefix, next)
		next++
		return number
	}
}

func main() {
	issue := nextInvoiceNumber("INV", 12)
	fmt.Println(issue())
	fmt.Println(issue())
}
~~~

Expected output:

~~~text
INV-0012
INV-0013
~~~

Each constructor call creates independent state. This is not a secure or persistent ID generator: a restart resets it, and concurrent calls need synchronization.

> **Go Proverb:** Clear is better than clever.

Use a closure when captured state simplifies the caller and has a clear lifetime. If state needs inspection, persistence, or coordination, a struct with a method is often clearer.

> **Common mistakes:** Expecting captured variables to reset on each call; sharing mutable closure state without synchronization; using a process-local counter as a durable identifier.

> **Idiomatic way:** Name the returned function's purpose and document whether it mutates state.

#### Mid-chapter task 3 — Per-customer quote sequence

**Description:** Return an independent quote-reference generator for a customer prefix.

**Requirements:** Implement newQuoteReferences(prefix string, first int) (func() string, error). Reject blank prefixes and non-positive starting numbers. Format references like Q-ACME-0007. Document that state is in-memory and single-goroutine.

**Example input/output:** Prefix Q-ACME, start 7 produces Q-ACME-0007, then Q-ACME-0008.

**Hint:** Capture the next sequence in the returned function; validate once in the constructor.

**Difficulty:** Easy.

**Reference:** [Task 3 solution](../solutions/ch02/task03/README.md).

### 4. defer, panic, and recover

defer schedules a call when the surrounding function returns, normally or by panic. Deferred calls run last-in, first-out. Arguments are evaluated when defer executes; a deferred closure can instead read variables later. Use defer for cleanup whose lifetime matches the function: closing a file, unlocking a mutex, or ending a span. For per-item cleanup in a loop, put each item in a helper so its resource closes each iteration.

panic unwinds the current goroutine and runs deferred calls. recover can intercept a panic only when called directly from a deferred function in that same goroutine. Do not use panic for ordinary validation, missing records, or I/O failures. A service boundary may recover to protect process availability, log a stack trace, and return a generic failure. Recovery does not reverse side effects or make partial financial work safe.

~~~go
package main

import "fmt"

func processBatch() {
	defer fmt.Println("release batch resources")
	defer fmt.Println("flush batch metrics")
	fmt.Println("process order batch")
}

func guarded(label string, work func()) {
	defer func() {
		if recover() != nil {
			fmt.Println(label, "recovered internal panic")
		}
	}()
	work()
}

func main() {
	processBatch()
	guarded("worker", func() { panic("unexpected invariant failure") })
	fmt.Println("worker process remains available")
}
~~~

Expected output:

~~~text
process order batch
flush batch metrics
release batch resources
worker recovered internal panic
worker process remains available
~~~

Production recovery boundaries should log the recovered value and stack; public responses should not expose internal details. recover cannot catch a panic in another goroutine.

> **Warning:** A panic is not a transaction rollback. If side effects already happened, recovering does not undo them.

> **Common mistakes:** Deferring cleanup in an outer loop; assuming deferred arguments update later; expecting a caller to recover a child goroutine's panic; continuing with corrupt state after recovery.

> **Idiomatic way:** Return expected failures as errors. Defer bounded cleanup near acquisition. Recover only at a boundary where the service can safely continue.

### 5. A testable pricing function

Reusable business functions take data in and return data plus an error. They do not read terminal input, print progress, or decide process exit codes. This separation lets the same logic serve a CLI or HTTP handler. For money, use integer minor units and validate arithmetic limits rather than binary floating point.

~~~go
package main

import (
	"errors"
	"fmt"
)

func quoteTotal(unitCents int64, quantity int, discountBPS int64) (int64, error) {
	if unitCents < 0 || quantity < 0 || discountBPS < 0 || discountBPS > 10_000 {
		return 0, errors.New("invalid quote input")
	}
	subtotal := unitCents * int64(quantity)
	return subtotal - subtotal*discountBPS/10_000, nil
}

func main() {
	total, err := quoteTotal(1299, 3, 500)
	if err != nil {
		fmt.Println("quote failed:", err)
		return
	}
	fmt.Println("total cents:", total)
}
~~~

Expected output:

~~~text
total cents: 3702
~~~

This teaching sample can overflow at very large values. The project must set bounds and demonstrate that the largest permitted subtotal and discount calculation fit in int64. Go does not automatically prevent integer overflow.

> **Tip:** A correct signature is a design aid: quoteTotal cannot print or terminate the process, and callers must decide how to handle failure.

## Chapter project — Configurable Pricing Calculator

### Overview and learning goals

Build a CLI quoting an order basket with integer cents, a configurable discount threshold and rate, and a generated quote reference. Apply multiple results, errors, function values/closures, variadic helpers, defer for file cleanup, and table-driven tests.

### Functional requirements

1. Accept flags discount-threshold cents and discount-bps. Defaults: 10,000 cents and 500 basis points.
2. Read one or more line arguments in name:unit-cents:quantity format. Names must be non-empty; price and quantity are positive integers.
3. Reject malformed input, rates above 10,000 basis points, and amounts outside documented bounds. Print errors to stderr and exit non-zero.
4. Compute subtotal, discount, and total using integer cents. Apply discount only when subtotal meets threshold.
5. Generate a reference such as QUOTE-0001 per invocation.
6. Print a stable summary with reference, lines, subtotal, discount, and total.
7. If output is specified, write the same summary to the file and close it on every return path.

### Non-functional requirements

- Business rules live in package pricing; CLI parsing, printing, and process exit live in main.
- No third-party dependencies, no floats for money, and no panic for bad input.
- Test parsing, discount boundaries, invalid values, and exact formatting.
- Document bounds for unit price and quantity.

### File structure

~~~text
ch02-pricequote/
├── go.mod
├── README.md
├── main.go
├── main_test.go
└── pricing/
    ├── quote.go
    └── quote_test.go
~~~

### File-by-file description

- go.mod: module path and go 1.23; no dependencies for this standard-library-only project.
- README.md: usage, flags, examples, numeric bounds, and verification commands; no duplicated implementation.
- main.go: flags, argument parsing, output destination lifecycle, and process exit behavior; no discount arithmetic.
- main_test.go: CLI-facing output or argument behavior tests via a testable helper; must not repeat domain tests.
- pricing/quote.go: Line, Discount, quote calculation, and reference-generator constructor; no terminal I/O.
- pricing/quote_test.go: table-driven valid, invalid, and boundary tests; must not call process exit.

### Step-by-step build guide

1. Define Line and a parser returning (Line, error); test malformed and boundary input.
2. Define type DiscountRule func(subtotalCents int64) int64 and a constructor validating settings.
3. Implement Quote(lines []Line, discount DiscountRule) (Quote, error). Validate before calculation.
4. Set upper bounds and prove the largest subtotal fits in int64; otherwise use checked multiplication.
5. Implement a reference closure and test it advances once per call.
6. Implement a formatter returning a string or writing to io.Writer; keep domain calculations out.
7. Parse flags and lines in main. Open output file, defer Close immediately after successful open, and check write/close errors where appropriate.
8. Add CLI examples to README; run formatting, vet, and tests.

### Acceptance criteria

- go test ./... and go vet ./... pass; source is gofmt-formatted.
- With threshold 10,000 and rate 500, coffee:1299:3 prints subtotal 3897, discount 0, total 3897.
- With threshold 3,000 and rate 500, the same line prints subtotal 3897, discount 194, total 3703; integer truncation is documented.
- Invalid quantity exits non-zero and writes a useful message to stderr.
- An output file contains the same summary as stdout.

### Stretch goals

- Add a fixed tax rate in basis points and document whether tax follows discount.
- Add JSON output using encoding/json.
- Add a callback-based line filter without creating a generic plugin framework.

**Reference solution:** [Configurable Pricing Calculator](../solutions/ch02/project/README.md).

## Recap

- A function signature is a contract for inputs, outputs, and failure.
- Return errors explicitly; do not use magic numbers for ordinary failure.
- Named results can help short functions, but explicit returns are usually clearer.
- Variadics are slices inside a function and must be the last parameter.
- Function values and closures support small policies and scoped state.
- Mutable closure state needs synchronization if shared across goroutines.
- Deferred calls execute LIFO; arguments are evaluated when defer runs.
- Panic is for exceptional programmer or invariant failures, not normal input errors.
- recover only works directly inside a deferred function in the panicking goroutine.
- Recovery does not undo side effects; separate business logic from I/O.

## Self-check quiz

1. Why check an error before using a function's other result?
2. What does a variadic parameter become inside its function?
3. In what order do deferred calls run?
4. What must be true for recover to catch a panic?
5. Why is a closure counter not automatically safe as a shared ID generator?

<details>
<summary>Answers</summary>

1. The result is usually zero or otherwise unusable on failure; the error indicates validity.
2. A slice of the parameter element type.
3. Last in, first out.
4. recover must be called directly by a deferred function in the same goroutine.
5. It mutates captured state without synchronization and resets when the process restarts.

</details>

## Further reading

- [A Tour of Go: Functions](https://go.dev/tour/basics/4)
- [Go specification: Function types](https://go.dev/ref/spec#Function_types)
- [Effective Go: Errors and Defer](https://go.dev/doc/effective_go)
- [Go Blog: Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
- [Go Proverbs](https://go-proverbs.github.io/)
- [errors](https://pkg.go.dev/errors), [fmt](https://pkg.go.dev/fmt), [strconv](https://pkg.go.dev/strconv)

