# Chapter 05 — Interfaces and Composition

## Title and overview

Interfaces describe behavior without requiring inheritance or a declaration that a type implements them. This makes Go code easy to compose, but it also makes oversized interfaces and overly broad any values easy to create. This chapter teaches small interfaces, method-based substitution, embedding, type assertions, typed nil values, Stringer, and the standard Reader/Writer contracts. The project builds a payment-method simulator with interchangeable strategies and no real payment integration.

## Learning objectives

After this chapter you can:

- Define small interfaces around the behavior a caller needs.
- Explain implicit interface satisfaction and the “accept interfaces, return structs” guideline.
- Use embedding for composition and understand method promotion.
- Use type assertions and type switches safely.
- Explain why an interface containing a nil pointer is not itself nil.
- Implement fmt.Stringer and use io.Reader/io.Writer contracts.
- Avoid using any where a useful static type is available.

## Concepts

### 1. Implicit interfaces and small behavioral contracts

An interface lists methods. A type satisfies it by having the required methods; the type does not name the interface. This lets the package that consumes a behavior define the smallest contract it needs. A method that only needs to write should ask for io.Writer, not a large application-specific output system. A concrete implementation can stay in another package without importing the interface package.

~~~go
package main

import "fmt"

type Payer interface {
	Pay(amountCents int64) (Receipt, error)
}

type Receipt struct {
	Method      string
	AmountCents int64
}

type StoreCredit struct{}

func (StoreCredit) Pay(amountCents int64) (Receipt, error) {
	if amountCents <= 0 {
		return Receipt{}, fmt.Errorf("amount must be positive")
	}
	return Receipt{Method: "store credit", AmountCents: amountCents}, nil
}

func charge(payer Payer, amountCents int64) (Receipt, error) {
	return payer.Pay(amountCents)
}

func main() {
	receipt, err := charge(StoreCredit{}, 2500)
	if err != nil {
		fmt.Println("payment failed:", err)
		return
	}
	fmt.Println(receipt.Method, receipt.AmountCents)
}
~~~

Expected output:

~~~text
store credit 2500
~~~

StoreCredit implements Payer implicitly because it has the exact method set. The caller depends on the behavior, not on a particular struct. Returning the concrete Receipt keeps the result's capabilities visible to callers.

> **Why Go does it this way:** Implicit satisfaction avoids declaration coupling and supports interfaces that are discovered from the caller's needs.

> **Non-idiomatic:** Define a broad interface with every operation a family of types might ever need.
>
> **Idiomatic:** Define a small interface where a caller needs substitution. Return a concrete result or concrete implementation when callers benefit from its full API.

> **Common mistakes:** Creating interfaces for every struct before substitution is needed; exporting interfaces just to mirror concrete types; including methods a caller never uses.

> **Idiomatic way:** Keep interfaces small and close to the consumer. Accept a behavior when it improves testing or substitution; otherwise accept a concrete type.

#### Mid-chapter task 1 — Diagnose a nil interface

**Description:** Explain and reproduce the difference between a nil interface and an interface holding a nil pointer.

**Requirements:** Define a tiny interface with one method, a pointer type implementing it, a nil pointer variable, and an interface assigned from that pointer. Print both equality checks. Explain what the interface stores conceptually and why calling the method may panic unless the receiver handles nil.

**Example input/output:** The pointer is nil: true. The interface is nil: false.

**Hint:** An interface value carries a dynamic type and a dynamic value. It is nil only when both are absent.

**Difficulty:** Easy.

**Reference:** [Task 1 solution](../solutions/ch05/task01/README.md).

### 2. Stringer and the Reader/Writer contracts

fmt.Stringer is the small interface with one String() string method. Implementing it gives fmt and other packages a human-readable representation. Do not use Stringer as a serialization format: display text can change and often omits data.

io.Reader and io.Writer are foundational interfaces. Reader produces bytes; Writer consumes bytes. They let functions work with files, network connections, buffers, and test doubles without knowing which one is supplied. io.Copy transfers bytes from a Reader to a Writer and returns both the copied count and an error.

~~~go
package main

import (
	"fmt"
	"io"
	"strings"
)

type Transfer struct {
	Reference string
	Cents     int64
}

func (transfer Transfer) String() string {
	return fmt.Sprintf("transfer %s: %d cents", transfer.Reference, transfer.Cents)
}

func copyReport(destination io.Writer, source io.Reader) error {
	_, err := io.Copy(destination, source)
	return err
}

func main() {
	transfer := Transfer{Reference: "TR-204", Cents: 8500}
	var report strings.Builder
	if err := copyReport(&report, strings.NewReader(transfer.String()+"\n")); err != nil {
		fmt.Println("copy report:", err)
		return
	}
	fmt.Print(report.String())
}
~~~

Expected output:

~~~text
transfer TR-204: 8500 cents
~~~

strings.Builder is a Writer, and strings.Reader is a Reader. copyReport accepts only the two capabilities it uses, so it can be tested with in-memory values and reused with files or sockets later.

> **Common mistakes:** Returning unstable Stringer output as an API protocol; assuming Reader returns all requested bytes in one Read call; ignoring an error from io.Copy.

> **Idiomatic way:** Read and write through the standard contracts, check errors, and keep formatting separate from durable encoding.

#### Mid-chapter task 2 — Write a payment receipt adapter

**Description:** Implement a small adapter that writes a receipt to an io.Writer.

**Requirements:** Define a Receipt value and a function WriteReceipt(io.Writer, Receipt) error. Include the reference and integer cents. Propagate writer errors. Demonstrate it with strings.Builder and a failing fake writer in a test.

**Example input/output:** Receipt TR-204 for 8500 cents writes “TR-204: 8500 cents” followed by a newline.

**Hint:** fmt.Fprintf returns an error. A type implementing Write([]byte) (int, error) can simulate a failed destination.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch05/task02/README.md).

### 3. Composition with embedding

Go has no class inheritance. Struct embedding places a field inside another struct and promotes some of its fields and methods for convenient access. The embedded value remains a field; embedding does not make the outer value a subtype of the embedded type. It is a composition tool, not a command to expose every embedded method as public API.

~~~go
package main

import "fmt"

type AuditStamp struct {
	Reference string
}

func (stamp AuditStamp) AuditLabel() string {
	return "audit:" + stamp.Reference
}

type CardAttempt struct {
	AuditStamp
	LastFour string
}

func (attempt CardAttempt) Summary() string {
	return fmt.Sprintf("%s card ending %s", attempt.AuditLabel(), attempt.LastFour)
}

func main() {
	attempt := CardAttempt{AuditStamp: AuditStamp{Reference: "PAY-81"}, LastFour: "4242"}
	fmt.Println(attempt.Reference)
	fmt.Println(attempt.Summary())
}
~~~

Expected output:

~~~text
PAY-81
audit:PAY-81 card ending 4242
~~~

AuditStamp is an explicitly named field and its method is promoted, so attempt.AuditLabel() is valid. The outer type can still add its own behavior. Prefer named fields when promotion would make ownership or collisions unclear.

> **Common mistakes:** Treating embedding as inheritance; embedding a large dependency only to expose its entire API; creating ambiguous promoted field names.

> **Idiomatic way:** Compose focused types. Embed when promotion makes a useful, stable part of the outer API; otherwise use a named field and delegate explicitly.

### 4. Type assertions, type switches, and any

The predeclared any is an alias for interface{}. It can hold a value of any type, but it provides no useful operation until the program checks the dynamic type. This can be appropriate at boundaries such as decoded heterogeneous data or formatting helpers. Inside domain code, prefer a concrete type or a small interface when the allowed behavior is known.

A type assertion asks whether an interface's dynamic value has a specific type. The two-result form reports failure without panicking. A type switch handles several possible dynamic types and keeps each case statically typed.

~~~go
package main

import "fmt"

func describe(value any) string {
	switch typed := value.(type) {
	case string:
		return "text: " + typed
	case int64:
		return fmt.Sprintf("cents: %d", typed)
	case nil:
		return "no value"
	default:
		return fmt.Sprintf("unsupported %T", typed)
	}
}

func main() {
	var value any = int64(7200)
	cents, ok := value.(int64)
	fmt.Println("assertion:", cents, ok)
	fmt.Println(describe("invoice"))
	fmt.Println(describe(value))
	fmt.Println(describe(nil))
}
~~~

Expected output:

~~~text
assertion: 7200 true
text: invoice
cents: 7200
no value
~~~

The one-result assertion panics if the dynamic type does not match. Use it only when a mismatch means a programmer invariant has been broken; otherwise use the comma-ok form or a type switch.

> **Warning:** any does not validate data or make a value safe. Assertions at untrusted boundaries must handle failure.

> **Common mistakes:** Using any to avoid designing a useful type; assuming all decoded numbers have a particular concrete type; using a one-result assertion on input that can vary.

> **Idiomatic way:** Keep dynamic typing near boundaries. Convert once into domain types, then use static types and small interfaces inside the program.

#### Mid-chapter task 3 — Payment strategy selection

**Description:** Implement two payment strategies behind a small interface and select between them without a type switch in the charge workflow.

**Requirements:** Define a PaymentMethod interface with a method that processes positive integer cents and returns a receipt or error. Implement a card strategy and a bank-transfer strategy. A function that charges must accept the interface and should not inspect concrete types. Return a concrete receipt struct.

**Example input/output:** Charging 2500 cents by bank transfer returns a receipt with method “bank transfer” and amount 2500.

**Hint:** Keep strategy-specific behavior in each implementation. The workflow should call the interface method and propagate its result.

**Difficulty:** Medium.

**Reference:** [Task 3 solution](../solutions/ch05/task03/README.md).

### 5. Typed nil and interface boundaries

An interface value is nil only when it has no dynamic type and no dynamic value. Assigning a nil pointer to an interface gives the interface a dynamic type, so comparing the interface to nil is false. A method call may then panic when it dereferences the nil receiver. This is a frequent source of surprising “non-nil error” or “non-nil dependency” checks.

~~~go
package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	var readerPointer *strings.Reader
	var reader io.Reader = readerPointer
	fmt.Println("pointer is nil:", readerPointer == nil)
	fmt.Println("interface is nil:", reader == nil)

	var missing io.Reader
	fmt.Println("empty interface is nil:", missing == nil)
}
~~~

Expected output:

~~~text
pointer is nil: true
interface is nil: false
empty interface is nil: true
~~~

Avoid building generic reflection helpers that try to decide whether every possible interface value is “really nil.” Instead, design APIs so nil is not an allowed implementation state, use concrete values where possible, or let a pointer implementation define safe nil-receiver behavior. When accepting an interface from external code, document its nil contract.

> **Common mistakes:** Returning a typed nil pointer as an error; assuming interface == nil detects a nil pointer inside it; calling a method without knowing whether the implementation supports nil receivers.

> **Idiomatic way:** Return a literal nil interface for “no error.” Keep nil-sensitive interface contracts narrow and explicit.

## Chapter project — Payment-Method Simulator

### Overview and learning goals

Build a local simulator that selects among card, bank-transfer, and store-credit strategies. It does not contact payment networks or move real money. Use integer cents, a small PaymentMethod interface, a concrete Receipt result, Stringer output, and injected Reader/Writer boundaries for the CLI.

### Functional requirements

1. Accept one command: simulate METHOD AMOUNT_CENTS. Supported methods are card, bank, and credit.
2. Reject zero or negative amounts and malformed integer input with a nonzero process exit.
3. Card charges add a configurable in-code fee of 250 basis points; bank and credit have zero fee. Compute fees with integer arithmetic and document truncation.
4. Each strategy implements PaymentMethod and returns a Receipt with method, amount, fee, and total cents.
5. The simulator accepts the PaymentMethod interface and returns a concrete Receipt. It must not branch on implementation type.
6. Implement fmt.Stringer for Receipt using deterministic text.
7. The CLI prints the receipt to stdout and errors to stderr. Unit tests can supply their own Writer values without a real terminal.
8. Include a fake PaymentMethod in tests to verify that Simulator delegates through the interface.

### Non-functional requirements

- Standard library only; no network requests and no real payment credentials.
- Money is integer minor units throughout; no float arithmetic.
- Reject arithmetic overflow before calculating fee or total.
- Keep transport parsing in main and payment rules in package payments.
- Test each strategy, invalid inputs, fee rounding, fake substitution, and exact Stringer output.

### File structure

~~~text
ch05-paymentsim/
├── go.mod
├── README.md
├── main.go
├── main_test.go
└── payments/
    ├── payment.go
    ├── methods.go
    ├── simulator.go
    └── simulator_test.go
~~~

### File-by-file description

- go.mod: module path and go 1.23; no third-party dependency declarations.
- README.md: command syntax, simulation limits, integer fee policy, and verification commands; no implementation copy.
- main.go: argument parsing, strategy selection, simulator invocation, output, and process exit; no fee calculation.
- main_test.go: CLI run tests with injected arguments and writers; no direct calls to os.Exit.
- payments/payment.go: PaymentMethod interface, Receipt value, and String method; no concrete strategy selection.
- payments/methods.go: Card, BankTransfer, and StoreCredit implementations with their fee rules; no CLI parsing.
- payments/simulator.go: Simulator.Process accepting PaymentMethod and validating common amount/result invariants; no type switch over strategy types.
- payments/simulator_test.go: strategy and simulator tests, including a fake PaymentMethod; no terminal I/O.

### Step-by-step build guide

1. Define Receipt with private or exported fields and a deterministic String method. Include integer amount, fee, and total.
2. Define the smallest PaymentMethod contract the simulator needs. Keep strategy names in their implementations.
3. Implement shared checked arithmetic for fee and total. With basis points, fee is amountCents * rateBPS / 10,000; check multiplication before computing.
4. Implement Card, BankTransfer, and StoreCredit as values or pointers. Keep their receiver choices consistent and avoid typed nil strategy values.
5. Implement Simulator.Process by validating the amount, calling method.Pay, and validating returned receipt invariants. Do not inspect the concrete method type.
6. Create a fake method in tests that records the amount and returns a known receipt. Verify delegation without changing production code.
7. Parse METHOD and AMOUNT_CENTS in main. Return errors from a run function and let main choose the process exit code.
8. Test every strategy, card fee truncation, overflow, invalid amount, Stringer output, and fake substitution.
9. Run the three documented CLI examples and confirm the output is stable.

### Acceptance criteria

- go test ./... and go vet ./... pass; gofmt is clean.
- simulate card 10000 prints card amount 10000 cents, fee 250 cents, total 10250 cents.
- simulate bank 10000 prints bank transfer amount 10000 cents, fee 0 cents, total 10000 cents.
- simulate credit 2500 succeeds with zero fee.
- Invalid method, malformed amount, zero amount, or overflow exits non-zero with an error on stderr.
- A fake strategy test proves the simulator delegates through the interface and returns the concrete Receipt.

### Stretch goals

- Add a fee rate to Card through a constructor that validates basis points.
- Add a second card network implementation and demonstrate that Simulator.Process needs no change.
- Add an io.Writer-based receipt export function and test it with a failing writer.

**Reference solution:** [Payment-Method Simulator](../solutions/ch05/project/README.md).

## Recap

- Interfaces describe behavior and are satisfied implicitly by method sets.
- Small interfaces keep dependencies narrow and easy to fake.
- Accept interfaces when substitution helps; return concrete types when their full API is useful.
- Embedding composes a value and promotes methods; it is not inheritance.
- Use comma-ok assertions or type switches when dynamic types may vary.
- any is flexible but gives callers no operation without a type check.
- A typed nil pointer inside an interface makes the interface itself non-nil.
- Stringer is for human-readable formatting, not durable serialization.
- Reader and Writer make byte processing reusable and testable.
- Keep type switches at dynamic boundaries and domain workflows behavior-based.

## Self-check quiz

1. How does a type satisfy an interface in Go?
2. Why should a package define a small interface close to the consumer?
3. What does embedding do, and why is it not inheritance?
4. When can an interface containing a nil pointer compare unequal to nil?
5. What are the core methods of io.Reader and io.Writer contracts?

<details>
<summary>Answers</summary>

1. It has the methods required by the interface; no declaration is required.
2. It limits coupling to only the behavior the caller uses and makes substitution simple.
3. It includes a field and may promote its methods; the outer value is still a distinct type and not a subtype.
4. When the interface has a dynamic type describing the pointer even though the dynamic pointer value is nil.
5. Reader exposes Read([]byte) (int, error); Writer exposes Write([]byte) (int, error).

</details>

## Further reading

- [A Tour of Go: Interfaces](https://go.dev/tour/methods/9)
- [Go specification: Interface types](https://go.dev/ref/spec#Interface_types)
- [Effective Go: Interfaces and embedding](https://go.dev/doc/effective_go#interfaces)
- [Go Blog: The Laws of Reflection](https://go.dev/blog/laws-of-reflection)
- [Go Proverbs](https://go-proverbs.github.io/)
- [fmt](https://pkg.go.dev/fmt), [io](https://pkg.go.dev/io), [errors](https://pkg.go.dev/errors)

