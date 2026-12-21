# Chapter 01 — Language Basics

## Title and overview

Go's basic syntax is intentionally small, but its rules shape how production code communicates intent. This chapter covers declarations, types, constants, conversions, control flow, and formatted output. You will practice making invalid states harder to represent and making command-line behavior predictable. The first test in Chapter 00 was a smoke test; here you will add table-driven tests to meaningful domain behavior, with a deeper testing chapter later.

## Learning objectives

After this chapter you can:

- Declare variables with var and :=, explain zero values, and spot shadowing.
- Choose among Go's basic numeric, boolean, and string types and perform explicit conversions.
- Use constants and iota for stable related values.
- Write if, for, range, and switch control flow and explain why goto is almost always a poor choice.
- Format values using fmt verbs and detect formatting mismatches.
- Write a first table-driven test for deterministic business logic.

## Concepts

### 1. Declarations, zero values, and scope

A declaration binds a name to a value and type. Use var when you need the zero value, want to state a type, or are declaring outside a function. Inside a function, short declaration (:=) is idiomatic when the initial value makes the type clear. A short declaration can reassign an existing variable only in the same lexical block and only when at least one name on the left is new. A nested block can shadow a name instead of changing it.

Every declared variable starts with its type's zero value. Integers and floats start at zero, bool at false, string at empty, pointers at nil. Zero values make useful defaults possible, but be aware that a nil map can be read and cannot be assigned to; collections get a full treatment in Chapter 03.

This runnable program shows declarations and a common shadowing bug. Save it as main.go in a module and run go run .

~~~go
package main

import "fmt"

func main() {
	var attempts int
	var approved bool
	customer := "Mina"

	if customer := "Nadia"; customer != "" {
		fmt.Println("inside:", customer)
	}
	fmt.Println("outside:", customer, "attempts:", attempts, "approved:", approved)
}
~~~

Expected output:

~~~text
inside: Nadia
outside: Mina attempts: 0 approved: false
~~~

The if initializer declares a new customer scoped to the if. It does not update the outer customer. This can be useful for a short local value, but using the same name makes accidental shadowing harder to notice.

> **Non-idiomatic:** Reuse an outer variable with a same-name short declaration inside nested scopes and assume the outer value changes.
>
> **Idiomatic:** Use a distinct name such as normalizedCustomer when the nested value differs, or assign with = when reassignment is intended.

> **Why Go does it this way:** Lexical scopes keep temporary names local. Short declarations reduce ceremony while the compiler's unused-variable rule catches incomplete local work.

> **Common mistakes:** Assuming := always means “assign”; confusing package-level and function-level scope; leaving a local variable unused; expecting a zero-valued map to accept writes.

#### Mid-chapter task 1 — Score bands

**Description:** Convert a numeric exam score into a stable letter band.

**Requirements:** Write a function taking an integer score and returning a label plus an error outside 0 through 100. Use clear boundaries: A 90–100, B 80–89, C 70–79, D 60–69, F 0–59. Do not print inside the function.

**Example input/output:** Input 89 returns B and nil error. Input 100 returns A. Input -1 returns an error and no grade.

**Hint:** Validate the allowed range before selecting a band; then use a switch with descending thresholds.

**Difficulty:** Easy.

**Reference:** [Task 1 solution](../solutions/ch01/task01/README.md).

### 2. Types, constants, and conversions

Go's basic types include bool, string, signed integers, unsigned integers, floating-point numbers, and complex numbers. Use int for ordinary indexing/counts unless an API or file format specifies a width. Use int64 for fixed-width values such as a database field explicitly defined as bigint. Do not use uint simply to express “this should not be negative”; validating a signed input is often clearer than allowing unsigned underflow.

Go does not convert between numeric types implicitly. This avoids silent truncation but requires deliberate conversions. Converting float64 to int truncates the fractional part toward zero. Converting a wider integer to a narrower one can lose high bits. Check ranges before conversions at input boundaries. A conversion is not validation.

Constants are immutable compile-time values. A constant can be untyped until its use gives it a type. iota increments within a const block. It can define related numeric values, but exported API statuses often benefit from explicit strings because the meaning is visible in logs and JSON.

This complete program defines order states and converts a user-entered quantity after checking it.

~~~go
package main

import (
	"fmt"
	"strconv"
)

const (
	statePending = iota
	statePaid
	stateCancelled
)

func main() {
	const centsPerDollar = 100
	quantity, err := strconv.Atoi("3")
	if err != nil || quantity < 0 {
		fmt.Println("invalid quantity")
		return
	}
	unitCents := int64(1299)
	totalCents := unitCents * int64(quantity)
	fmt.Println("paid state:", statePaid, "items:", quantity)
	fmt.Println("total cents:", totalCents, "dollars:", float64(totalCents)/centsPerDollar)
}
~~~

Expected output:

~~~text
paid state: 1 items: 3
total cents: 3897 dollars: 38.97
~~~

The example stores money as integer cents and converts only for display. Real financial code needs checked arithmetic and explicit currency handling; the capstone defines that model. The sample's small multiplication is safe, but a general multiplication function must check overflow before multiplying.

> **Go Proverb:** A little copying is better than a little dependency.

Here the standard library's strconv handles parsing; no extra package is needed. The proverb is not a reason to duplicate complex functionality: choose a dependency when it removes meaningful risk or maintenance.

> **Common mistakes:** Comparing values after an unsafe narrowing conversion; using floating point for persisted financial amounts; mixing signed and unsigned values; using iota values as a permanent wire format without documenting their stability.

> **Idiomatic way:** Parse and validate at boundaries, use explicit conversions, and keep persisted money in integer minor units with a currency. Use named constants for domain meaning.

#### Mid-chapter task 2 — Typed unit conversion

**Description:** Convert a distance in kilometers to meters and centimeters.

**Requirements:** Parse a nonnegative decimal number, reject parse errors, NaN, infinities, and values outside the documented maximum. Keep the calculation in float64 until formatting; explain why converting to int would truncate a fractional input.

**Example input/output:** Input 1.25 produces 1250 meters and 125000 centimeters. Input -2 is rejected.

**Hint:** strconv.ParseFloat handles syntax; math.IsNaN and math.IsInf reject non-finite values.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch01/task02/README.md).

### 3. Conditions, loops, switch, and goto

An if condition must be bool; Go has no truthy/falsy conversion. An initializer is useful for values used only in the condition and branches. A for loop has three familiar forms: counter loop, condition-only loop, and unconditional loop. range iterates collections and strings. Chapter 03 will explain byte offsets and Unicode when ranging strings.

A switch runs the first matching case and exits automatically. It can switch on a value or on conditions. Prefer a switch when it presents exclusive cases more clearly than a long chain. Use continue to proceed to the next loop iteration and break to leave the nearest loop or switch. Labeled break can exit a specific enclosing loop when needed, but use it sparingly.

Go has goto, which jumps to a label within the same function. It is legal, but usually makes control flow harder to follow and can jump around initialization in ways that are restricted. Do not use goto for ordinary loops, errors, or retries. A narrow cleanup pattern can justify it in low-level code, but defer and small helper functions are normally clearer.

This complete example validates order quantities and totals valid line items with a loop and switch.

~~~go
package main

import "fmt"

type Item struct {
	Name string
	Cents int64
	Quantity int
}

func main() {
	items := []Item{{"notebook", 499, 2}, {"pen", 125, 3}, {"damaged mug", 800, -1}}
	var total int64
	for _, item := range items {
		if item.Quantity < 0 {
			fmt.Println("skip invalid quantity for", item.Name)
			continue
		}
		switch {
		case item.Quantity == 0:
			fmt.Println("skip zero quantity for", item.Name)
		case item.Cents <= 0:
			fmt.Println("skip invalid price for", item.Name)
		default:
			total += item.Cents * int64(item.Quantity)
		}
	}
	fmt.Println("total cents:", total)
}
~~~

Expected output:

~~~text
skip invalid quantity for damaged mug
total cents: 1373
~~~

The example shows flow, not a complete financial calculation: production totals need overflow checks and a currency model. continue avoids nesting the rest of the loop under an else branch.

> **Common mistakes:** Forgetting that map range order is unspecified; placing a broad switch case before a more specific one; using goto as a substitute for structured control flow; assuming every loop executes at least once.

> **Idiomatic way:** Validate early, return or continue early, and keep the happy path visible. Use switch for clear mutually exclusive cases and labels only when they materially simplify nested control flow.

#### Mid-chapter task 3 — Deterministic payment formatting

**Description:** Format a payment summary using fmt verbs.

**Requirements:** Show a customer name as a string, reference as a zero-padded six-digit integer, and amount in cents as integer cents plus a two-decimal display amount. Demonstrate %s, %06d, %d, and %.2f. Return the formatted string so it can be tested.

**Example input/output:** Customer Amina, reference 42, cents 8750 produces lines including reference: 000042 and amount: 87.50.

**Hint:** Use fmt.Sprintf to build a string. For a numeric display amount, divide float64(cents) by 100 only at the output boundary; never use that value for storage or equality.

**Difficulty:** Easy.

**Reference:** [Task 3 solution](../solutions/ch01/task03/README.md).

### 4. Formatting verbs and first tests

fmt.Printf writes formatted text to a writer; fmt.Sprintf returns it as a string; fmt.Fprintf writes to a supplied writer. Common verbs include %s for strings, %q for quoted strings, %d for decimal integers, %f for floating-point values, %.2f for two digits after the decimal point, %t for booleans, and %T for a value's type. %v prints a default representation and %+v includes field names for structs. %#v prints a Go-syntax-like representation useful during debugging but usually not for a stable user-facing protocol.

A formatting mismatch is a bug clue. fmt.Printf may print a diagnostic such as %!d(string=...) when the verb and value type do not match. go vet often catches printf-style mismatches. Don't suppress the warning; correct the verb or convert intentionally.

> **Why Go does it this way:** fmt uses explicit verbs so the output contract is visible at the call site. This is flexible for human-readable text, while dedicated encoders should be used for machine-readable formats.

> **Common mistakes:** Using %d for a string or %f for an integer; treating %#v as a stable serialization format; rounding a display float and then reusing it as a stored value.

The following runnable example gives predictable output.

~~~go
package main

import "fmt"

func main() {
	customer := "Amina"
	reference := 42
	cents := int64(8750)
	fmt.Printf("customer: %s\n", customer)
	fmt.Printf("reference: %06d\n", reference)
	fmt.Printf("cents: %d\n", cents)
	fmt.Printf("display amount: %.2f\n", float64(cents)/100)
	fmt.Printf("name type: %T\n", customer)
}
~~~

Expected output:

~~~text
customer: Amina
reference: 000042
cents: 8750
display amount: 87.50
name type: string
~~~

The formatting string is part of the program's output contract. For JSON, CSV, or protocol data, use the encoding package for that format rather than assembling it with printf verbs.

> **Non-idiomatic:** Use fmt.Sprintf to concatenate a fixed string and integer in a hot loop without a reason.
>
> **Idiomatic:** Use strconv for simple conversions or fmt for human-readable formatted output. Measure before changing clear code in a performance-sensitive path.

> **Tip:** When a value may contain user-provided text, %q can make invisible whitespace and quotes visible during diagnostics.

### 5. Constants for domain labels

A numeric iota enum is compact, but accidentally exposing its ordinal can create a compatibility hazard. A typed string status is often clearer in a beginner-facing API and in logs. This example uses explicit strings and a switch to validate a status.

~~~go
package main

import "fmt"

type PaymentStatus string

const (
	PaymentPending PaymentStatus = "pending"
	PaymentSettled PaymentStatus = "settled"
	PaymentFailed PaymentStatus = "failed"
)

func canRefund(status PaymentStatus) bool {
	return status == PaymentSettled
}

func main() {
	status := PaymentStatus("settled")
	fmt.Println("status:", status, "refundable:", canRefund(status))
}
~~~

Expected output:

~~~text
status: settled refundable: true
~~~

A defined type improves naming but does not validate arbitrary conversions. Callers can still convert a string to PaymentStatus, so validate external values before using them. Keep constants unexported unless other packages need them.

> **Why Go does it this way:** Defined types add domain meaning without adding runtime wrapper objects. They stay lightweight, while validation remains an explicit boundary concern.

> **Common mistakes:** Assuming a defined string type guarantees a valid member; assuming iota's numeric values can be renumbered after persistence or publication.

> **Idiomatic way:** Represent internal states with a defined type and validate at external boundaries. If ordinals are persisted, assign explicit values and treat them as schema.

## First test: table-driven score classification

A table-driven test keeps representative inputs and expected outcomes together. The testing package is part of the standard library. Each case should verify behavior, including error boundaries; use subtests so a failure names its case. The following runnable program and test file are a two-file example: put them in one module directory declaring Go 1.23.

~~~go
package main

import (
	"fmt"
)

func grade(score int) (string, error) {
	if score < 0 || score > 100 {
		return "", fmt.Errorf("score %d is outside 0..100", score)
	}
	switch {
	case score >= 90:
		return "A", nil
	case score >= 80:
		return "B", nil
	case score >= 70:
		return "C", nil
	case score >= 60:
		return "D", nil
	default:
		return "F", nil
	}
}

func main() {
	result, err := grade(100)
	if err != nil {
		fmt.Println("grade unavailable")
		return
	}
	fmt.Println(result)
}
~~~

Expected program output:

~~~text
A
~~~

~~~go
package main

import "testing"

func TestGrade(t *testing.T) {
	tests := []struct {
		name string
		score int
		want string
		wantErr bool
	}{
		{name: "top of A", score: 100, want: "A"},
		{name: "B boundary", score: 80, want: "B"},
		{name: "failing score", score: 59, want: "F"},
		{name: "negative rejected", score: -1, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := grade(tt.score)
			if (err != nil) != tt.wantErr {
				t.Fatalf("grade(%d) error = %v, wantErr %t", tt.score, err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("grade(%d) = %q, want %q", tt.score, got, tt.want)
			}
		})
	}
}
~~~

Expected test output:

~~~text
ok  example.com/course/ch01/06-first-test  0.002s
~~~

The test file shares the main package with the program above. It checks boundaries and invalid input, not the internal switch layout. Test names explain intent when a case fails. Chapter 11 covers test design, fakes, fuzzing, and integration strategies in depth.

> **Why Go does it this way:** Tests are ordinary Go files in the same package or an external test package, discovered by naming convention. This keeps the test runner integrated with compilation and modules.

> **Common mistakes:** Sharing mutable fixtures across cases; asserting only that an error exists without checking expected behavior; depending on test execution order.

> **Idiomatic way:** Give table cases meaningful names, keep tests independent, and assert observable results and stable error contracts.

## Chapter Project — Unit converter CLI

### Overview and learning goals

Build a unit-conversion command that converts a temperature or distance based on explicit command-line mode. This applies declarations, validation, numeric conversion, conditions, loops, formatting, and a table-driven first test. Earlier Chapter 00 habits apply: module setup, standard-library docs, gofmt, and tool checks.

### Functional requirements

1. Support exactly two modes: c-to-f and km-to-m.
2. Accept one numeric value after the mode; reject missing/extra arguments, parse errors, NaN, and infinity.
3. Reject temperatures below absolute zero (-273.15 C) and distances below zero; document maximum accepted distance as 1,000,000 km.
4. Convert Celsius to Fahrenheit using F = C × 9/5 + 32.
5. Convert kilometers to meters using 1 km = 1000 m.
6. Print a stable human-readable result with a mode-specific unit suffix and at most two fractional digits, trimming unnecessary trailing zeroes.
7. Invalid input writes a concise usage/error to stderr and exits nonzero.
8. Put parsing and conversion logic in testable functions that return errors, not process exits.

Example input and output:

~~~bash
go run . c-to-f 20
go run . km-to-m 1.25
~~~

~~~text
20 C = 68 F
1.25 km = 1250 m
~~~

Invalid example:

~~~bash
go run . c-to-f -300
~~~

~~~text
error: temperature is below absolute zero
usage: unitconv (c-to-f|km-to-m) VALUE
~~~

### Non-functional requirements

- Standard library only; declare Go 1.23.
- No floating-point amount persistence; these are physical unit conversions, not monetary calculations.
- Do not use goto.
- Use fmt or strconv deliberately and test the chosen rounding/display policy.
- Unit tests cover exact boundaries, fractional input, malformed input, and non-finite values.
- Pass gofmt, go test ./..., go vet ./..., and go build ./....

### File structure

~~~text
ch01-unitconv/
├── go.mod
├── main.go
├── convert.go
├── convert_test.go
└── README.md
~~~

### File-by-file description

- go.mod: declares the learner module path and Go 1.23. It must have no third-party dependencies.
- main.go: parses mode/arguments, calls conversion functions, prints output/errors, and selects exit status. It must not implement conversion formulas or call os.Exit from conversion code.
- convert.go: defines mode or conversion functions, validates values and limits, and formats the result. It must not inspect os.Args or write directly to stdout/stderr.
- convert_test.go: table-tests conversions, boundaries, malformed/non-finite values, and formatting. It must not depend on local time, OS, or network.
- README.md: documents grammar, formulas, limits, sample invocations, and checks. It must not promise more precision than the chosen display format.

### Step-by-step build guide

1. Initialize the module and declare Go 1.23.
2. Define a small result structure or separate pure functions for temperature and distance conversion.
3. Parse the mode first, then parse exactly one finite float value; reject extra input rather than silently ignoring it.
4. Validate absolute zero and the documented distance cap before computing.
5. Decide on output precision. One approach is strconv.FormatFloat(value, 'f', -1, 64), then compose units with fmt.Sprintf; this emits necessary digits without forced trailing zeroes. Test expected cases.
6. Keep process exit in main. A helper returning (string, error) is easy to table-test.
7. Add boundary tests and malformed-input tests before manual CLI checks.
8. Run gofmt, build, vet, test, then execute the documented sample commands.

### Acceptance criteria

- go test ./..., go vet ./..., and go build ./... pass.
- c-to-f 20 prints 20 C = 68 F.
- km-to-m 1.25 prints 1.25 km = 1250 m.
- c-to-f -300 reports below absolute zero and exits nonzero.
- NaN, +Inf, negative distance, missing mode/value, and extra arguments are rejected.
- Conversion functions can be called without a terminal or process exit.

### Stretch goals

1. Add Fahrenheit-to-Celsius and meters-to-kilometers while keeping mode parsing explicit.
2. Support JSON output using encoding/json with stable field names.
3. Add a precision flag with a documented range and tests for rounding behavior.

**Reference solution:** [Unit converter solution](../solutions/ch01/project/README.md), with the same file structure.

## Recap

- Use := for clear local initialization; use var for explicit types and useful zero values.
- Watch lexical shadowing: a nested := can create a different variable.
- Go requires explicit conversions, and conversions can lose data.
- Constants express stable values; iota is useful but ordinals can become a compatibility contract.
- Use structured if/for/switch control flow; avoid goto for routine flow.
- Use fmt verbs that match value types, and vet formatting code.
- Test boundary behavior with named table cases.

## Self-check quiz

1. What is the difference between := and =?
2. Why does converting float64(3.9) to int not validate that the value is integral?
3. What values does iota produce in a three-entry const block beginning with iota?
4. Why should a money amount be stored in integer minor units rather than float64?
5. What does a table-driven test improve, and what does it not prove?

<details>
<summary>Answers</summary>

1. := declares at least one new variable in the current scope and may initialize it; = assigns to already-declared variables.
2. Conversion truncates toward zero; it does not report fractional loss or validate a business rule.
3. 0, 1, and 2.
4. Binary floating-point cannot represent many decimal fractions exactly; integer minor units make storage and arithmetic intent explicit, though overflow and currency still need handling.
5. It organizes behavior cases and names failures; it does not prove untested cases or system-wide correctness.

</details>

## Further reading

- [The Go specification: declarations and scope](https://go.dev/ref/spec#Declarations_and_scope)
- [The Go specification: constants and iota](https://go.dev/ref/spec#Iota)
- [The Go specification: conversions](https://go.dev/ref/spec#Conversions)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Blog](https://go.dev/blog/)
- [Go Proverbs](https://go-proverbs.github.io/)
- Standard packages: [fmt](https://pkg.go.dev/fmt), [strconv](https://pkg.go.dev/strconv), [math](https://pkg.go.dev/math), [testing](https://pkg.go.dev/testing)
