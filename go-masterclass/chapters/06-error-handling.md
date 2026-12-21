# Chapter 06 — Error Handling

## Title and overview

Go represents expected failure as an error value that travels through ordinary control flow. Good error handling says what failed, preserves useful identity for callers, and avoids logging or reacting to the same failure at every layer. This chapter covers the error interface, sentinel and custom errors, wrapping, errors.Is/errors.As, joined validation, and the narrow role of panic/recover. The file-based Expense Tracker applies those practices while storing money as integer cents.

## Learning objectives

After this chapter you can:

- Explain the error interface and return errors for expected failures.
- Use sentinel errors for stable categories and custom types for structured details.
- Wrap errors with %w and inspect chains with errors.Is and errors.As.
- Combine independent validation errors with errors.Join.
- Add context at boundaries and handle/log failures once.
- Distinguish recoverable errors from programmer panics and recover only at deliberate boundaries.
- Preserve integer minor-unit amounts in a file-backed domain model.

## Concepts

### 1. The error interface and sentinel errors

The predeclared error identifier is an interface with one method: Error() string. A function returns nil on success or a non-nil value that describes failure. The text is for humans; callers should not make decisions by matching error strings because wording can change and localization may alter it.

A sentinel error is a package-level value representing a stable category. A caller can compare it directly when no wrapping is involved, but errors.Is is the standard way to search wrapped chains. Give sentinels meaningful names and use them sparingly; they are categories, not a place to encode dynamic details.

~~~go
package main

import (
	"errors"
	"fmt"
)

var ErrInsufficientFunds = errors.New("insufficient funds")

func debit(balanceCents, amountCents int64) (int64, error) {
	if amountCents <= 0 {
		return balanceCents, fmt.Errorf("amount must be positive")
	}
	if amountCents > balanceCents {
		return balanceCents, ErrInsufficientFunds
	}
	return balanceCents - amountCents, nil
}

func main() {
	balance, err := debit(5000, 7200)
	if errors.Is(err, ErrInsufficientFunds) {
		fmt.Println("declined; balance remains:", balance)
		return
	}
	fmt.Println("new balance:", balance)
}
~~~

Expected output:

~~~text
declined; balance remains: 5000
~~~

The domain operation returns a decision and does not print. Its caller chooses a user-facing message. The returned balance remains unchanged on failure, which is an explicit part of the function's contract.

> **Non-idiomatic:** Return an error string like “declined” and compare err.Error() to that exact text.
>
> **Idiomatic:** Use a sentinel for stable classification or a custom type for structured details, and inspect it with errors.Is or errors.As.

> **Why Go does it this way:** Errors are ordinary values, so callers can choose how much context to add and where to handle a failure.

> **Common mistakes:** Ignoring an error; using string comparisons; returning nil error with a failed result; logging and then returning the same error as if it were handled.

> **Idiomatic way:** Check errors immediately, preserve the original cause when adding context, and make one layer responsible for user-visible handling or logging.

#### Mid-chapter task 1 — Classify expense failures

**Description:** Classify invalid-expense and missing-file failures.

**Requirements:** Create a named sentinel for invalid expense data. Preserve os.ErrNotExist when the storage layer wraps an open failure. Verify callers can still use errors.Is after wrapping. Do not make tests depend on the exact full error string.

**Example input/output:** Loading a missing file returns an error where errors.Is(err, os.ErrNotExist) is true.

**Hint:** Wrap with fmt.Errorf using %w. Use a distinct sentinel only when callers need to branch on the category.

**Difficulty:** Easy.

**Reference:** [Task 1 solution](../solutions/ch06/task01/README.md).

### 2. Custom error types and wrapping

A custom error type carries details that callers may need to inspect, such as a field name, invalid value, or retry delay. Its Error method provides readable text. errors.As searches the error chain and assigns a matching concrete error to a target pointer. Wrapping with %w preserves the original cause; using %v formats the cause but breaks that identity relationship.

~~~go
package main

import (
	"errors"
	"fmt"
)

type FieldError struct {
	Field string
	Value string
}

func (problem *FieldError) Error() string {
	return fmt.Sprintf("invalid %s value %q", problem.Field, problem.Value)
}

func parseAmount(raw string) error {
	if raw == "" {
		return &FieldError{Field: "amount_cents", Value: raw}
	}
	return nil
}

func validateRequest(raw string) error {
	if err := parseAmount(raw); err != nil {
		return fmt.Errorf("validate expense: %w", err)
	}
	return nil
}

func main() {
	err := validateRequest("")
	var fieldErr *FieldError
	if errors.As(err, &fieldErr) {
		fmt.Println("field:", fieldErr.Field)
	}
	fmt.Println("error:", err)
}
~~~

Expected output:

~~~text
field: amount_cents
error: validate expense: invalid amount_cents value ""
~~~

Pass a pointer to a variable of the target error type to errors.As. The target must be a pointer to that type (or interface), which is why the example declares *FieldError and passes &fieldErr. A library can expose useful types, but avoid making callers depend on details that should remain private.

> **Common mistakes:** Wrapping with %v when callers need errors.Is/As; passing the wrong target shape to errors.As; creating a unique error type for every branch with no caller need.

> **Idiomatic way:** Wrap once per useful abstraction boundary. Use custom types when structured data matters, sentinels when a stable category matters, and plain errors for local messages.

#### Mid-chapter task 2 — Collect validation errors

**Description:** Validate an expense's category, description, and amount and report independent failures together.

**Requirements:** Return errors.Join of all failed checks. A valid expense returns nil. Callers must be able to use errors.Is for the invalid amount sentinel even when several checks fail. Do not stop after the first independent field error.

**Example input/output:** Empty category and amount zero returns a joined error matching ErrInvalidCategory and ErrInvalidAmount.

**Hint:** Append each field error to a []error, then call errors.Join. Joining zero errors returns nil.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch06/task02/README.md).

### 3. errors.Is, errors.As, and errors.Join

errors.Is asks whether an error or anything it wraps matches a target. errors.As asks whether the chain contains a value assignable to a target type. Use Is for categories and As for structured error data. Starting with Go 1.20, errors.Join combines independent errors; Is and As examine the joined error tree as well as wrapped errors.

Joining is useful for form validation where several fields can be corrected at once. It is usually not useful to join unrelated infrastructure failures just to avoid choosing a primary outcome. Keep error output understandable and avoid leaking secrets or raw credentials.

~~~go
package main

import (
	"errors"
	"fmt"
)

var (
	ErrCategoryRequired = errors.New("category is required")
	ErrAmountRequired   = errors.New("amount must be positive")
)

func validate(category string, cents int64) error {
	var problems []error
	if category == "" {
		problems = append(problems, ErrCategoryRequired)
	}
	if cents <= 0 {
		problems = append(problems, ErrAmountRequired)
	}
	return errors.Join(problems...)
}

func main() {
	err := validate("", 0)
	fmt.Println("has category error:", errors.Is(err, ErrCategoryRequired))
	fmt.Println("has amount error:", errors.Is(err, ErrAmountRequired))
	fmt.Println("valid input error is nil:", validate("travel", 2500) == nil)
}
~~~

Expected output:

~~~text
has category error: true
has amount error: true
valid input error is nil: true
~~~

The joined text is implementation formatting for a human; tests and callers should use Is and As rather than parse it. If one failure prevents checking later fields, return it directly instead of joining.

> **Tip:** Validate independent fields together, but keep authorization, database, and network failures on their own control-flow paths.

### 4. Add context and handle errors once

An error should gain context as it crosses a meaningful boundary. A parser can say which field failed; a repository can identify which record or operation failed; a command boundary can decide what to display and which exit status to use. Avoid repeating the same context at every call level. Avoid logging an error in a helper and then logging it again in its caller.

~~~go
package main

import (
	"errors"
	"fmt"
)

var ErrRecordMissing = errors.New("record not found")

func loadExpense(reference string) error {
	return fmt.Errorf("load expense %q: %w", reference, ErrRecordMissing)
}

func run(reference string) error {
	if err := loadExpense(reference); err != nil {
		return fmt.Errorf("list command: %w", err)
	}
	return nil
}

func main() {
	err := run("EXP-41")
	fmt.Println("not found:", errors.Is(err, ErrRecordMissing))
	fmt.Println("context:", err)
}
~~~

Expected output:

~~~text
not found: true
context: list command: load expense "EXP-41": record not found
~~~

Each layer adds context that it uniquely knows. The top-level boundary can log or print once. In an HTTP server, it would map a domain error to an appropriate response; a repository should not decide HTTP status codes.

> **Common mistakes:** Logging the same error at every layer; adding vague context like “failed”; swallowing an error after printing; exposing filesystem paths, SQL details, or secrets to end users.

> **Idiomatic way:** Return wrapped errors up to a boundary that can act. Add clear operation context and separate internal diagnostics from user-facing messages.

#### Mid-chapter task 3 — Preserve a wrapping chain

**Description:** Wrap a storage error through parser, service, and command layers while retaining classification.

**Requirements:** Build at least three meaningful context layers. The final error must still match a sentinel through errors.Is. If a custom ParseError is used, errors.As must also find it. Do not duplicate identical context at every layer.

**Example input/output:** A missing file error is recognizable with errors.Is(err, os.ErrNotExist) after the final command wrapper.

**Hint:** Every wrapping layer that should preserve identity uses %w. Use %v only when you intentionally do not expose a cause through the chain.

**Difficulty:** Medium.

**Reference:** [Task 3 solution](../solutions/ch06/task03/README.md).

### 5. Errors and panic boundaries

Use errors for expected runtime conditions: invalid input, missing files, unavailable dependencies, or business-rule rejection. A panic means normal control flow cannot continue safely, often because of a programmer bug or a violated internal invariant. Do not panic merely to avoid writing an error return.

recover only catches a panic when called directly by a deferred function in the same goroutine. A command-line program might not recover at all and can let a programmer panic crash visibly. A long-lived server may recover at a request boundary to protect unrelated requests, but it should log a stack trace and return a generic failure. Recovery does not undo partial writes or restore invariants. Never use it as transaction rollback.

~~~go
package main

import "fmt"

func runBoundary(work func()) {
	defer func() {
		if recovered := recover(); recovered != nil {
			fmt.Println("request failed safely")
		}
	}()
	work()
}

func main() {
	runBoundary(func() { panic("internal invariant") })
	fmt.Println("next request can run")
}
~~~

Expected output:

~~~text
request failed safely
next request can run
~~~

The boundary deliberately avoids showing the panic payload. A real boundary would also capture a stack trace through a logger and ensure that corrupted state is not reused. A panic in another goroutine is not caught here.

> **Warning:** Recovering a panic does not mean the operation failed cleanly. If state may be inconsistent, stop or discard that worker/request context rather than continuing blindly.

## Chapter project — File-Based Expense Tracker

### Overview and learning goals

Build a CLI that appends, lists, and totals expenses stored in a CSV file. Expenses use integer cents and are validated before storage. The project reinforces sentinels, structured validation errors, wrapping, errors.Is/errors.As, and one top-level error handler.

### Functional requirements

1. Support add FILE CATEGORY AMOUNT_CENTS DESCRIPTION, list FILE, and total FILE commands.
2. Store a CSV header followed by category, amount cents, and description fields. Use encoding/csv rather than splitting on commas manually.
3. Reject blank category/description and non-positive amounts. Return all independent validation errors together.
4. Adding to a nonexistent file starts a new expense file. Listing or totaling a nonexistent file reports no records, or follows another clearly documented policy.
5. Preserve integer cents in storage and output. Never convert through float64.
6. Malformed CSV and invalid stored amounts include record context and preserve their underlying parse error where applicable.
7. Print useful command errors once to stderr and exit non-zero. Do not log the same error at each layer.
8. A total that would overflow int64 is rejected without printing a partial total.

### Non-functional requirements

- Standard library only.
- Keep validation and storage in package expense; keep argument parsing and process exit in main.
- Use errors.Is for sentinel categories and errors.As for structured validation or record errors.
- Write tests for validation, CSV round-trip, malformed records, missing file behavior, and total overflow.
- Document CSV format and that integer cents are currency-neutral; the project does not perform currency conversion.

### File structure

~~~text
ch06-expenses/
├── go.mod
├── README.md
├── main.go
├── main_test.go
└── expense/
    ├── expense.go
    ├── store.go
    └── expense_test.go
~~~

### File-by-file description

- go.mod: module name and go 1.23; standard library only.
- README.md: command syntax, CSV format, error behavior, examples, and verification commands; no duplicate implementation.
- main.go: command parsing, missing-file policy, output, and process exit; no CSV encoding or validation rules.
- main_test.go: CLI tests with injected arguments and output writers; no direct os.Exit calls.
- expense/expense.go: Expense type, sentinels/custom validation error, Validate, Add, and checked Total; no filesystem access.
- expense/store.go: CSV Load and Save functions and record-numbered errors; no command parsing or user-facing printing.
- expense/expense_test.go: table-driven validation, totals, persistence, malformed-record, and error-chain tests; no real terminal dependency.

### Step-by-step build guide

1. Define Expense with category, amount cents, and description. Add ErrInvalidExpense and a ValidationError carrying the field and reason.
2. Implement Validate and return errors.Join for independent invalid fields. Let errors.Is identify the broad invalid-expense category and errors.As expose details.
3. Implement Add as a pure operation that validates and returns a new slice, leaving input unchanged if invalid.
4. Implement Total with checked addition; reject overflow instead of returning a wrapped negative total.
5. Implement Load with encoding/csv. Check the header, validate field count, parse cents with strconv.ParseInt, and wrap each failure with its record number and source error.
6. Implement Save by encoding all records into a bytes.Buffer with csv.Writer, check Writer.Error, then write the bytes to the requested path.
7. In main, handle errors.Is(err, os.ErrNotExist) for the documented empty-store policy. Keep logging or printing at this boundary only.
8. Make run accept args and output writers. Test add/list/total behavior without invoking os.Exit.
9. Verify round-trip, malformed file, missing file, joined validation, and overflow behavior.

### Acceptance criteria

- go test ./... and go vet ./... pass; all Go files are gofmt-formatted.
- Adding “travel 2500 train” then totaling prints 2500 cents.
- Listing emits one stable row per expense in insertion order.
- Invalid category and zero amount produce a joined validation error recognizable with errors.Is.
- Malformed CSV reports its record number and remains inspectable as a parse error with errors.As or errors.Is.
- A missing-file add creates a new CSV file; list and total on a missing file print an empty result according to the documented policy.
- Overflow returns an error and never prints a partial total.

### Stretch goals

- Add a date field parsed with time and report date-specific errors while preserving integer cents.
- Add a delete-by-index command and return a sentinel for an out-of-range record.
- Write to a temporary file and rename it into place, documenting platform and durability limits.

**Reference solution:** [File-Based Expense Tracker](../solutions/ch06/project/README.md).

## Recap

- An error is a value implementing Error() string; nil means success.
- Use sentinels for stable categories and custom error types for structured details.
- Wrap with %w when callers should retain errors.Is/errors.As behavior.
- Use errors.Is for category matching and errors.As for structured error data.
- errors.Join combines independent failures and returns nil when given none.
- Add context when a layer knows a useful operation or record name.
- Handle or log failures at the layer that can take meaningful action.
- Use errors for expected failures and panic for exceptional programmer/invariant failures.
- recover is goroutine-local and does not roll back side effects.
- Keep monetary amounts in integer minor units and check arithmetic overflow.

## Self-check quiz

1. What method makes a value an error?
2. Why use %w instead of %v when wrapping an error?
3. When should a caller use errors.Is versus errors.As?
4. What does errors.Join do when all inputs are nil?
5. Why does recovering a panic not guarantee a safe operation result?

<details>
<summary>Answers</summary>

1. Error() string.
2. %w preserves the cause in the error chain for errors.Is and errors.As.
3. Is checks for a category/value; As finds a value assignable to a target error type.
4. It returns nil.
5. Work may have partially changed state before the panic, and recover does not undo those side effects.

</details>

## Further reading

- [A Tour of Go: Errors](https://go.dev/tour/methods/19)
- [Go specification: Errors](https://go.dev/ref/spec#Errors)
- [Effective Go: Errors](https://go.dev/doc/effective_go#errors)
- [Go Blog: Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)
- [Go Proverbs](https://go-proverbs.github.io/)
- [errors](https://pkg.go.dev/errors), [fmt](https://pkg.go.dev/fmt), [encoding/csv](https://pkg.go.dev/encoding/csv), [strconv](https://pkg.go.dev/strconv)

