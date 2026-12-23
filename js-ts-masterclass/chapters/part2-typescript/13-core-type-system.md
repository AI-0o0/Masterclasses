# 13 · The Core Type System

## Overview

TypeScript types describe which operations are safe according to the checker. They are not runtime guards. This chapter builds the everyday vocabulary: inference, literal widening, unions, narrowing, object types, assertions, and exhaustiveness.

## Learning objectives

- Predict when an inferred type widens and preserve literals intentionally.
- Narrow unions with control-flow facts and discriminants.
- Explain any, unknown, never, and void by their permitted operations.
- Distinguish type aliases from interfaces and structural compatibility from exact object shapes.
- Use satisfies and assertions carefully.
- Make switches exhaustive with never.

## Inference, widening, and narrowing

The compiler begins with an inferred type. A mutable let string can widen to string because it may later hold another string. A const binding initialized with a literal often keeps that literal type. Control-flow analysis refines the current type after checks and assignments.

```text
unknown union ──typeof/in/=== guard──► narrowed branch type
      │                                    │
      └────── branch merge after if ───────┘
               control-flow analysis
```

### Predict the output 1

```ts
let mode = "test";
mode = "production";
console.log(mode.toUpperCase());
```

<details><summary>Answer and reasoning</summary>

PRODUCTION. The mutable binding widens to string so a later string assignment is valid. The runtime value is the last assignment.

</details>

### Predict the output 2

```ts
const payment = { status: "pending" } as const;
console.log(payment.status);
```

<details><summary>Answer and reasoning</summary>

pending. as const preserves the literal type and marks the property readonly to TypeScript. It does not freeze the runtime object.

</details>

### Predict the output 3

```ts
function label(value: string | number): string {
  if (typeof value === "number") return value.toFixed(2);
  return value.toUpperCase();
}
console.log(label(3.5), label("usd"));
```

<details><summary>Answer and reasoning</summary>

3.50 USD. The typeof branch narrows number|string to number in one branch and string in the other, allowing each member's methods.

</details>

Discriminated unions encode alternatives as objects with a shared literal key. Narrowing on that key makes each branch's fields available and lets the compiler reject impossible combinations.

<!-- source-file: solutions/ch13/examples/narrowing/run.ts -->

```ts
type Payment =
  | { status: "pending"; paymentId: string }
  | { status: "posted"; paymentId: string; ledgerSequence: number }
  | { status: "rejected"; paymentId: string; reason: string };

function describe(payment: Payment): string {
  switch (payment.status) {
    case "pending":
      return "waiting " + payment.paymentId;
    case "posted":
      return "sequence " + payment.ledgerSequence;
    case "rejected":
      return "reason " + payment.reason;
  }
}

console.log(
  describe({ status: "posted", paymentId: "pay-11", ledgerSequence: 8 }),
);
```

Expected output

```text
sequence 8
```

> **Common misconception** A union means every member's properties are available at once. Only common properties are available before narrowing.

> **Idiomatic way** Use a literal discriminant for domain states rather than a collection of loosely related optional fields.

> **Interview Question** What is control-flow narrowing? **Model answer** The checker tracks guards and assignments along each path and refines a variable's possible types where a fact is established.

> **Interview Question** Why preserve a literal with as const? **Model answer** It retains a narrow compile-time value such as a status tag. It does not provide runtime immutability.

> **Interview Question** What is a discriminant? **Model answer** A shared property, usually a string literal, that distinguishes union variants and drives safe narrowing.

### Task: repair a widened status

Create a status constant used in a discriminated union and fix the assignment error without asserting the whole object. Hint: annotate the variable with the union or preserve the literal at its source. Difficulty: Easy. Reference: [narrowing task](../../solutions/ch13/tasks/narrowing.md).

## any, unknown, never, and void

any opts out of checking and allows arbitrary operations. unknown accepts any value but requires narrowing before use. never is the empty set of values and appears where a path cannot produce a value, such as a function that throws or an impossible exhaustiveness branch. void describes a function result that callers should ignore. A void callback may still return a value that its caller discards.

```text
unknown ──prove shape──► usable type
any ──disable checks──► unchecked operations
all union members handled ──remaining type──► never
function return intentionally ignored ──► void
```

### Predict the output 1

```ts
const value: unknown = "posted";
console.log(typeof value === "string" ? value.toUpperCase() : "other");
```

<details><summary>Answer and reasoning</summary>

POSTED. The runtime guard establishes a string before the method call. unknown itself does not grant string operations.

</details>

### Predict the output 2

```ts
function stop(): never {
  throw new Error("closed");
}
try {
  stop();
} catch {
  console.log("caught");
}
```

<details><summary>Answer and reasoning</summary>

caught. A never-returning function does not complete normally. The throw transfers control to catch.

</details>

### Predict the output 3

```ts
const callbacks: Array<() => void> = [() => 99];
console.log(callbacks[0]?.());
```

<details><summary>Answer and reasoning</summary>

99 at runtime. void tells TypeScript callers to ignore a callback's return value. It does not force JavaScript to return undefined. The optional call also accounts for noUncheckedIndexedAccess.

</details>

The experiment takes unknown and explicitly narrows it before using type-specific operations.

<!-- source-file: solutions/ch13/examples/unknown/run.ts -->

```ts
function describeInput(value: unknown): string {
  if (typeof value === "string") return value.toUpperCase();
  if (typeof value === "number") return String(value * 2);
  return "unsupported";
}

console.log(describeInput("paid"), describeInput(21), describeInput(null));
```

Expected output

```text
PAID 42 unsupported
```

> **Common misconception** unknown and any mean the same thing. unknown requires proof before use, while any suppresses that protection.

> **Rule of Thumb** Accept unknown at untrusted boundaries. Keep any isolated to a compatibility adapter and convert it immediately.

> **Interview Question** When does never appear in an exhaustive switch? **Model answer** After every member has been handled, the remaining variable narrows to never. Assigning it to never makes a new unhandled union member a compile error.

> **Interview Question** How is void different from undefined? **Model answer** undefined is a JavaScript value and a precise TypeScript type. void describes an ignored function result and has special assignment behavior for callbacks.

> **Interview Question** Why is any dangerous? **Model answer** It propagates unchecked assumptions and can hide runtime failures from the compiler.

### Task: make the switch exhaustive

Add a declined payment variant to a formatter and use assertNever. Identify the compile error before adding the new case. Difficulty: Medium. Reference: [exhaustiveness task](../../solutions/ch13/tasks/exhaustiveness.md).

## Object types, assertions, and interfaces

TypeScript is structurally typed: required members determine compatibility. Excess-property checking is an extra check applied especially to fresh object literals. It is not a general exact-object-type rule. A type assertion asks the checker to trust the programmer and does not convert or validate the value. satisfies checks compatibility without replacing the expression's inferred type. Use interfaces for extendable object contracts and type aliases for unions and compositions; both can describe object shapes.

### Predict the output

<!-- source-file: solutions/ch13/examples/objects/run.ts -->

```ts
interface PaymentView {
  readonly paymentId: string;
  readonly amount?: number;
}

const stored = { paymentId: "pay-13", internalNote: "manual review" };
const view: PaymentView = stored;
const draft = { paymentId: "pay-14", amount: 125 } satisfies PaymentView;

console.log(view.paymentId, draft.amount ?? 0);
```

<details><summary>Answer and reasoning</summary>

`pay-13 125`. `stored` has the required `paymentId`, so structural assignment allows it even though it also has `internalNote`. `satisfies` checks `draft` against `PaymentView` while preserving the inferred `amount` property. Neither construct freezes or validates the object at runtime.

</details>

Expected output

```text
pay-13 125
```

> **Warning** Non-null assertion ! removes null or undefined from a static type without proving anything at runtime. Prefer a branch, a throwing helper, or a validated lookup.

> **Interview Question** Why can a stored object with extra fields pass structural assignment? **Model answer** TypeScript checks that the source has the target's required members. Excess-property checking is stricter for fresh object literals, not a general exact-object rule.

> **Interview Question** What does `satisfies` preserve? **Model answer** It checks compatibility with the target type while retaining the expression's own inferred type, instead of replacing it with the target type.

> **Interview Question** Are `readonly` and optional properties runtime controls? **Model answer** No. They affect static checking; JavaScript can still mutate the object unless runtime mechanisms such as `Object.freeze` are used.

### Task: compare excess-property checking

Assign a fresh object literal to a narrow type, then assign a previously stored variable with the same required property plus an extra field. Explain why the first line can fail while the second succeeds. Difficulty: Medium. Reference: [assignability task](../../solutions/ch13/tasks/assignability.md).

## Chapter project: payment state machine

Build a typed payment state model and runtime parser using [the full project specification](../../solutions/ch13/project/README.md). The reference solution includes runtime and type tests.

## Recap

- Inference begins from expressions and widens mutable values where needed.
- Guards refine union members along control-flow paths.
- Discriminated unions keep state-specific data together.
- unknown is safe input, any opts out, never is unreachable, and void is an ignored result.
- Structural compatibility is based on required members.
- Excess-property checks are not exact runtime object checks.
- Assertions and as const have no runtime validation or freezing effect.
- Exhaustiveness with never catches missing union cases.

## Self-check quiz

1. Predict the output of describeInput for a number and null.
2. Why can a callback typed as returning void still return 99 at runtime?
3. What does a fresh-literal excess-property check mean?
4. How does never help with exhaustive unions?
5. Does satisfies perform runtime validation?

<details><summary>Answers</summary>

1. 42 unsupported for inputs 21 and null.
2. TypeScript treats the result as ignorable, but JavaScript still returns the value.
3. The checker flags extra properties when directly checking a fresh literal against a target shape. Stored values use structural compatibility.
4. After all cases, the remaining variable must be never. New variants then cause a compile error until handled.
5. No. It checks static compatibility and is erased.

</details>

## Further reading

- [TypeScript Handbook: narrowing](https://www.typescriptlang.org/docs/handbook/2/narrowing.html), [everyday types](https://www.typescriptlang.org/docs/handbook/2/everyday-types.html), and [object types](https://www.typescriptlang.org/docs/handbook/2/objects.html).
- [TypeScript: functions and void callbacks](https://www.typescriptlang.org/docs/handbook/2/functions.html).
- [MDN JavaScript types](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Data_structures) and [ECMAScript language specification](https://tc39.es/ecma262/).
- [Vitest](https://vitest.dev/) for runtime and type-oriented tests.
