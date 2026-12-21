# Chapter 08 — Generics

## Title and overview

Generics let a function or type work with a family of concrete types while preserving compile-time type checking. Go added type parameters in 1.18 and the standard cmp package in 1.21. The feature is most useful when the same algorithm is valid across many types and the constraint says exactly what operations the algorithm needs. It is not a reason to make every helper generic. This chapter builds constraints, generic functions and data structures, and teaches when ordinary interfaces or domain types communicate intent better.

## Learning objectives

After this chapter you can:

- Declare type parameters and use them in functions and types.
- Read and write type sets, approximation terms, and unions in constraints.
- Use comparable and cmp.Ordered for map keys and ordering algorithms.
- Implement and test a generic set and stack.
- Explain why Go generics do not provide specialization or arbitrary operator overloading.
- Decide when a generic abstraction is clearer than a concrete domain API.

## Concepts

### 1. Type parameters and generic functions

A type parameter is a named placeholder in a function or type declaration. The caller supplies a type explicitly or the compiler infers it from arguments. The constraint lists what operations the implementation may perform. A constraint of any permits values but no type-specific operations beyond assignment, comparison to nil only when valid for all types, and passing onward.

~~~go
package main

import "fmt"

func Map[T, U any](values []T, transform func(T) U) []U {
	result := make([]U, len(values))
	for index, value := range values {
		result[index] = transform(value)
	}
	return result
}

func main() {
	cents := Map([]int{12, 25, 80}, func(dollars int) int { return dollars * 100 })
	fmt.Println(cents)
}
~~~

Expected output:

~~~text
[1200 2500 8000]
~~~

Map creates a result of the same length and does not mutate the input. Type inference finds T=int and U=int. A generic function should still document ownership and behavior like any other API.

> **Non-idiomatic:** Use any values in a slice and recover concrete types with assertions inside a loop.
>
> **Idiomatic:** Express the relationship between input and output types in type parameters so invalid combinations fail at compile time.

> **Why Go does it this way:** Go generics add reusable algorithms without replacing ordinary functions, interfaces, or concrete types. Constraints expose operations, not inheritance hierarchies.

> **Common mistakes:** Reaching for reflection where a type parameter works; assuming any permits arithmetic; adding a type parameter that does not materially help the API.

> **Idiomatic way:** Start with the concrete use cases. Add a generic function only when the same algorithm has multiple meaningful callers.

#### Mid-chapter task 1 — Convert invoice values

**Description:** Implement a typed transform helper for invoice line items.

**Requirements:** Write a generic Map function that allocates a result slice, preserves input order, and applies a supplied conversion. Do not use any or reflection internally. Test empty input and a conversion from quantity to extended cents.

**Example input/output:** Quantities [2 3] at 1250 cents each produce [2500 3750].

**Hint:** Make input and output types separate parameters: T and U.

**Difficulty:** Easy.

**Reference:** [Task 1 solution](../solutions/ch08/task01/README.md).

### 2. Constraints and type sets

A constraint is an interface used at compile time to describe allowed types and operations. Interfaces used as constraints may contain type terms such as ~int64, which includes types whose underlying type is int64, or unions such as int64 | uint64. A type set like this cannot generally be used as a normal runtime interface value. Keep constraints close to the generic code that needs them.

~~~go
package main

import "fmt"

type Integer interface {
	~int | ~int64 | ~uint | ~uint64
}

func Sum[T Integer](values []T) T {
	var total T
	for _, value := range values {
		total += value
	}
	return total
}

type Cents int64

func main() {
	fmt.Println(Sum([]Cents{250, 375, 500}))
}
~~~

Expected output:

~~~text
1125
~~~

The tilde permits the named type Cents because its underlying type is int64. Without tilde, the type set would name only the predeclared type, which could reject useful defined types. A constraint must guarantee every operation used by the generic body for every type in its set.

> **Common mistakes:** Defining a broad reusable constraint package before there are multiple users; putting methods and numeric type terms together without a clear need; expecting Go to infer a constraint from operations in the function body.

> **Idiomatic way:** Define a small local constraint, use the narrowest useful type set, and let compiler errors guide the allowed operations.

#### Mid-chapter task 2 — Sum named amounts safely

**Description:** Sum signed integer invoice amounts without converting them to float64.

**Requirements:** Accept a named type whose underlying type is int64. Reject overflow rather than silently wrapping. Leave input unchanged. Include values near the positive and negative limits in tests.

**Example input/output:** [100, 250, 75] returns 425; adding 1 to MaxInt64 returns an overflow error.

**Hint:** The constraint allows addition, but overflow checking remains an algorithm responsibility. Compare before adding.

**Difficulty:** Medium.

**Reference:** [Task 2 solution](../solutions/ch08/task02/README.md).

### 3. comparable, sets, and generic types

The predeclared comparable constraint permits types that can be compared with == and used as map keys. A generic set can therefore use map[T]struct{} internally. struct{} occupies no per-value fields and is a conventional set marker. The zero value of a map is nil and cannot be assigned into, so a set constructor or lazy initialization is needed before Add. A useful zero-value type must deliberately handle that fact.

~~~go
package main

import "fmt"

type Set[T comparable] struct {
	items map[T]struct{}
}

func (set *Set[T]) Add(value T) {
	if set.items == nil {
		set.items = make(map[T]struct{})
	}
	set.items[value] = struct{}{}
}

func (set Set[T]) Has(value T) bool {
	_, ok := set.items[value]
	return ok
}

func main() {
	var currencies Set[string]
	currencies.Add("USD")
	fmt.Println(currencies.Has("USD"), currencies.Has("EUR"))
}
~~~

Expected output:

~~~text
true false
~~~

The set's zero value is useful because Add initializes its internal map. Has on a nil map is safe. This set is not concurrency-safe; generic types do not make their internals synchronized. A caller needing concurrent writes should add a clear locking contract or use external synchronization.

> **Tip:** comparable allows equality and map keys, but some values with surprising equality behavior, such as interfaces holding non-comparable values, can still panic when compared. Keep the set's element type concrete at its call sites.

> **Common mistakes:** Forgetting to initialize a map; exposing the internal map; assuming map iteration gives a stable order; claiming goroutine safety without synchronization.

> **Idiomatic way:** Hide representation, document concurrency, and make the zero value either useful or explicitly invalid.

#### Mid-chapter task 3 — Implement set operations

**Description:** Add union and difference to a generic set.

**Requirements:** Return new sets without mutating either input. Support strings and a named comparable type such as AccountID. Add empty-set and duplicate-value cases. Do not promise deterministic map iteration order.

**Example input/output:** Union({USD, EUR}, {EUR, GBP}) contains USD, EUR, GBP exactly once.

**Hint:** Iterate the source set and call Add on a newly initialized result.

**Difficulty:** Medium.

**Reference:** [Task 3 solution](../solutions/ch08/task03/README.md).

### 4. Ordering constraints and when not to use generics

The cmp.Ordered constraint covers built-in ordered types and named types whose underlying type is ordered. It enables comparison-based helpers such as Min. It does not define a universal order for money across currencies, timestamps with policy, or business entities. Domain ordering often requires an explicit comparison function because the correct policy is part of the domain contract.

~~~go
package main

import (
	"cmp"
	"fmt"
)

func Min[T cmp.Ordered](left, right T) T {
	if left < right {
		return left
	}
	return right
}

func main() {
	fmt.Println(Min(1875, 1420))
	fmt.Println(Min("EUR", "USD"))
}
~~~

Expected output:

~~~text
1420
EUR
~~~

Lexical currency-code order is valid as a string comparison but is not an exchange-rate comparison. A generic Min is suitable for primitive values; avoid applying it to a business concept unless that order means something to users.

~~~go
package main

import "fmt"

type Money struct {
	Currency string
	Minor    int64
}

func Add(left, right Money) (Money, error) {
	if left.Currency != right.Currency {
		return Money{}, fmt.Errorf("currency mismatch: %s and %s", left.Currency, right.Currency)
	}
	return Money{Currency: left.Currency, Minor: left.Minor + right.Minor}, nil
}

func main() {
	total, err := Add(Money{Currency: "USD", Minor: 1250}, Money{Currency: "USD", Minor: 300})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s %d\n", total.Currency, total.Minor)
}
~~~

Expected output:

~~~text
USD 1550
~~~

This domain operation is deliberately concrete. It checks currency compatibility rather than allowing all integer combinations. A production Money type must also guard arithmetic overflow and validate currency-specific scale.

> **Go Proverb:** The bigger the interface, the weaker the abstraction.

Generic constraints are also contracts. A smaller constraint is easier to satisfy and easier to reason about.

> **Non-idiomatic:** Make Money[T] accept every integer-like type when every real caller uses int64 cents.
>
> **Idiomatic:** Keep the domain API concrete and use generics for reusable data-structure mechanics.

## Chapter project — Generic collections library

### Overview and learning goals

Build a small library with a generic set and stack plus a generic Min helper. This reinforces type parameters, comparable, cmp.Ordered, zero-value design, API tests, and the boundary between generic mechanics and domain rules.

### Functional requirements

1. Implement Set[T comparable] with Add, Remove, Has, Len, and Values.
2. Make the zero value usable for all set operations.
3. Implement Union and Difference without mutating their inputs.
4. Implement Stack[T any] with Push, Pop, Len, and zero-value use.
5. Return a clear boolean from Pop when the stack is empty; do not panic.
6. Implement Min[T cmp.Ordered] for two values.
7. Document that Values does not promise iteration order and that the types are not concurrent-safe.

### Non-functional requirements

- Use no third-party dependencies.
- Avoid exposing internal maps or slices.
- Test named comparable types, empty collections, duplicates, and mutation independence.
- Keep domain-specific money arithmetic out of the generic package.

### File structure

~~~text
ch08-collections/
├── go.mod
├── README.md
└── collections/
    ├── set.go
    ├── set_test.go
    ├── stack.go
    ├── stack_test.go
    └── ordered.go
~~~

### File-by-file description

- go.mod declares example.com/masterclass/collections and Go 1.23. It must not contain unnecessary dependencies.
- README.md explains semantics, zero-value behavior, ordering, and acceptance commands. It must not redefine API behavior inconsistently.
- collections/set.go defines Set and its public operations. It must not expose the underlying map or claim concurrency safety.
- collections/set_test.go covers set mutation, zero value, set operations, and named comparable types. It must not depend on map iteration order.
- collections/stack.go defines Stack and its public operations. It must not panic on empty Pop.
- collections/stack_test.go covers LIFO order, empty Pop, and zero-value use. It must not test private representation.
- collections/ordered.go defines Min using cmp.Ordered. It must not include domain-specific sorting policy.

### Step-by-step build guide

1. Declare Set[T comparable] with a private map and initialize lazily in Add.
2. Implement Remove, Has, and Len. Confirm nil-map reads behave safely.
3. Write Union and Difference using only public operations so the ownership behavior is clear.
4. Implement Stack[T any] with a private slice. Clear the popped slot before shrinking so pointer-bearing values can be collected.
5. Implement Pop as (T, bool) and return the zero value plus false when empty.
6. Add Min using cmp.Ordered and test integers and strings.
7. Run the acceptance commands and inspect the exported API with go doc.

### Acceptance criteria

- go test ./... and go vet ./... pass.
- go test -race ./... passes, while the package documentation still states that concurrent use is unsupported.
- The zero-value Set and Stack support Add/Push followed by lookup/Pop.
- Set operation results do not change when either input is later modified.
- Tests use membership checks rather than assuming map order.

### Stretch goals

- Add a bounded Stack constructor and a typed error for capacity exhaustion.
- Add Filter and Reduce helpers only after documenting their ownership and callback semantics.
- Benchmark a concrete set use against a map[T]struct{} call site.

**Reference solution:** [Generic collections reference](../solutions/ch08/project/README.md).

## Recap

- Type parameters express relationships between concrete types.
- Constraints grant only the operations their type set guarantees.
- Tilde terms include named types with a matching underlying type.
- comparable supports equality and map-key use.
- cmp.Ordered is appropriate for primitive ordered values, not every domain type.
- Generic collections still need explicit ownership and concurrency contracts.
- Keep zero-value behavior deliberate and useful.
- A concrete domain API is often clearer than a generic one.

## Self-check quiz

1. What does a constraint allow a generic function to do?
2. What does the tilde mean in a type term such as ~int64?
3. Why can Set use T as a map key?
4. Does cmp.Ordered define a meaningful ordering for exchange rates between currencies?
5. What should Pop return when a zero-value stack is empty?

<details>
<summary>Answers</summary>

1. It defines the permitted types and the operations available for every type in the set.
2. It includes named types whose underlying type is int64, in addition to int64 itself.
3. T is constrained by comparable, the requirement for map keys and == comparisons.
4. No. That domain requires an explicit business policy.
5. The zero value of T and false, without panicking.

</details>

## Further reading

- [Go Tour: Generics](https://go.dev/tour/generics/1)
- [An Introduction to Generics](https://go.dev/blog/intro-generics)
- [When To Use Generics](https://go.dev/blog/when-generics)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Go Proverbs](https://go-proverbs.github.io/)
- [cmp package](https://pkg.go.dev/cmp)

