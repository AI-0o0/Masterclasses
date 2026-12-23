# 15 · Generics and Type-Level Programming

## Overview

Generics preserve relationships between input and output types. Conditional and mapped types transform those relationships at compile time. This chapter focuses on useful patterns and teaches when a clever type costs more than it saves.

## Learning objectives

- Write generic functions with constraints and defaults.
- Use keyof, typeof, indexed access, conditional types, and infer.
- Explain distributive conditional types.
- Build mapped and template literal types.
- Reimplement selected utility types.
- Create branded values and typed Result flows.
- Recognize when a type-level abstraction harms readability.
- Use constraints, defaults, `const` type parameters, and `NoInfer` deliberately.
- Rebuild standard utility types from conditional, mapped, and template literal types.
- Test type contracts, including cases that must not compile.

## Generics, constraints, and indexed access

A generic parameter represents a type relationship chosen by the caller. A constraint states the operations the implementation requires. keyof produces keys of an object type. T[K] looks up the value type at a key. typeof captures a value's static type.

```text
input T ──constraint T extends Shape──► operation requiring Shape
      │
      └── key K extends keyof T ──► T[K] preserves property relation
```

### Predict the output 1

```ts
function first<T>(items: readonly T[]): T | undefined {
  return items[0];
}
console.log(first(["pay-1", "pay-2"]));
```

<details><summary>Answer and reasoning</summary>

pay-1. T is inferred as string. With noUncheckedIndexedAccess, an indexed read can be undefined, so the signature includes it.

</details>

### Predict the output 2

```ts
function get<T, Key extends keyof T>(value: T, key: Key): T[Key] {
  return value[key];
}
console.log(get({ currency: "USD", amount: 25 }, "currency"));
```

<details><summary>Answer and reasoning</summary>

USD. Key is inferred as the currency property literal, and T[Key] preserves that property's value type.

</details>

### Predict the output 3

```ts
type ElementType<T> = T extends readonly (infer Item)[] ? Item : never;
type Distributed = ElementType<readonly ["USD", "EUR"] | readonly [7, 8]>;
const values: Distributed[] = ["USD", "EUR", 7, 8];
console.log(values.join(","));
```

<details><summary>Answer and reasoning</summary>

USD,EUR,7,8. Because T is a naked type parameter on the left of extends, the conditional distributes across the union. infer captures each array's element type and combines them into "USD" | "EUR" | 7 | 8.

</details>

Conditional types can use infer to extract a function return or promise value. Wrapping the checked type in a tuple prevents distribution when the whole union should be tested at once.

<!-- source-file: solutions/ch15/examples/distribution/run.ts -->

```ts
type ElementType<T> = T extends readonly (infer Item)[] ? Item : never;
type Distributed = ElementType<readonly ["USD", "EUR"] | readonly [7, 8]>;
const values: Distributed[] = ["USD", "EUR", 7, 8];
console.log(values.join(","));
```

Expected output

```text
USD,EUR,7,8
```

> **Common misconception** Generics exist at runtime and inspect their type argument. Ordinary TypeScript type parameters are erased.

> **Idiomatic way** Start with the simplest generic signature that preserves a useful caller relationship. Add conditional complexity only when an API needs it.

> **Interview Question** What does T extends { id: string } provide? **Model answer** It constrains T so the implementation may read id while retaining the caller's more specific type.

> **Interview Question** What does infer do? **Model answer** It binds a type variable from a matched part of a conditional type.

> **Interview Question** When does a conditional type distribute? **Model answer** When the checked side is a naked type parameter, it evaluates each union member separately.

### Task: type a property accessor

Write a generic getProperty function constrained by keyof and prove that requesting a literal key returns its corresponding property type. Difficulty: Easy. Reference: [generic task](../../solutions/ch15/tasks/generics.md).

## Mapped and template literal types

Mapped types iterate over keys and can add or remove readonly and optional modifiers. Key remapping with as can rename or filter keys. Template literal types compose string literal unions into protocol names. These tools derive types from an existing source of truth, but can generate difficult errors if pushed too far.

<!-- source-file: solutions/ch15/examples/template/run.ts -->

```ts
type EventName<Resource extends string> =
  `${Resource}.created` | `${Resource}.deleted`;
const event: EventName<"account"> = "account.created";
console.log(event);
```

Expected output

```text
account.created
```

The built-in Partial, Required, Readonly, Pick, Omit, Record, Exclude, Extract, ReturnType, Parameters, and Awaited types are reusable transformations. A simplified Pick reimplementation is a mapped type over selected keys and their indexed property types. Do not redefine standard utilities in application code just to demonstrate the mechanism.

> **Common misconception** A mapped type validates a runtime object. It only transforms a static type.

> **Rule of Thumb** Derive repetitive static shapes from one canonical type, but validate data before claiming it matches.

### Task: derive event names

Create a template literal type for account and transfer created/updated events. Reject a misspelled event name at compile time. Difficulty: Medium. Reference: [mapped task](../../solutions/ch15/tasks/mapped.md).

## Brands, Result, and checked Money

A brand intersects a base type with a property keyed by a private unique symbol. It distinguishes values that share the same JavaScript representation. A brand is not a security boundary because assertions can forge it. Constructors should validate and be the ordinary creation path. Result encodes expected success or failure as a discriminated union. Money uses integer minor units and currency metadata, with checked arithmetic and string serialization for bigint JSON.

```text
raw input ──validate──► branded value
operation ────────────► Result<success, expected error>
Money ──minor bigint + currency──► JSON decimal string
```

> **Warning** Branded types prevent accidental mixing in checked code. They do not prove a network payload is valid.

### Task: add a branded identifier

Create a TenantId brand with a parser that rejects an empty string. Ensure a plain string cannot be passed to the repository function without parsing. Difficulty: Medium. Reference: [brand task](../../solutions/ch15/tasks/brands.md).

## Constraints in depth: what `extends` really buys

A constraint is a promise the caller makes so the implementation can do something specific. Without one, a generic `T` is almost opaque: the implementation cannot read properties or call methods, because the caller might supply anything. Each capability the implementation needs should appear in the constraint, and nothing more. An over-wide constraint, such as requiring a full `Account` when only `id` is read, rejects valid callers. An under-wide constraint forces assertions inside the implementation, which is the same coupling hidden in a worse place.

```ts
function indexById<T extends { readonly id: string }>(
  items: readonly T[],
): Map<string, T> {
  return new Map(items.map((item) => [item.id, item]));
}

const accounts = indexById([
  { id: "acc-1", balanceMinor: 500 },
  { id: "acc-2", balanceMinor: 250 },
]);
console.log(accounts.get("acc-1")?.balanceMinor);
```

Expected output

```text
500
```

Why it works this way: the constraint lets the implementation read `id`, while `T` still carries the caller's full object type, so `balanceMinor` survives in the returned `Map`. Returning `Map<string, { id: string }>` instead would throw away information the caller already had. Preserving caller information is the point of the generic; the constraint only licenses the operations.

Constraints can combine with intersections (`T extends HasId & HasVersion`), carry defaults, and relate two parameters to each other:

```ts
type ApiResponse<T = unknown> = { readonly data: T; readonly status: number };

function pluck<T, Key extends keyof T>(items: readonly T[], key: Key): T[Key][] {
  return items.map((item) => item[key]);
}

const totals = pluck(
  [{ currency: "USD", amount: 25 }, { currency: "EUR", amount: 40 }],
  "amount",
);
console.log(totals.join(","));
```

Expected output

```text
25,40
```

The default in `ApiResponse<T = unknown>` applies when the caller supplies no argument, which is safer than defaulting to `any`: an unparameterized response forces the reader to narrow `data` before use. Defaults belong on type aliases used in many places; on functions, inference usually supplies the argument and a default can mask a missing inference site.

Two refinements matter in real APIs. A `const` type parameter, written `<const T>`, asks inference to prefer literal and readonly tuple types, which suits configuration and route tables where widening `"USD"` to `string` would lose the contract. `NoInfer<T>` marks a position that must not drive inference, so one argument decides `T` and another is merely checked against it:

```ts
function createStore<const T extends readonly string[]>(keys: T): T {
  return keys;
}
const storeKeys = createStore(["accounts", "transfers"]);

function withFallback<T>(value: T | undefined, fallback: NoInfer<T>): T {
  return value ?? fallback;
}
const currency = withFallback<"USD" | "EUR">(undefined, "USD");
console.log(storeKeys.length, currency);
```

Expected output

```text
2 USD
```

A generic that appears only once in a signature is usually a smell. `function parse<T>(input: string): T` preserves no relationship; it is an assertion wearing a generic costume, and the caller can claim any result type. Prefer returning `unknown` and narrowing, or a schema whose output type is derived from a runtime validator. The relationship test is simple: a useful type parameter connects at least two positions, such as input to output, key to value, or element to container.

> **Interview Question** Why is `function identity<T>(value: T): T` useful but `function parse<T>(input: string): T` dangerous? **Model answer** The first connects input and output types. The second lets the caller assert any output type with no runtime evidence.

## Conditional types and `infer` in depth

A conditional type is a type-level branch: `T extends Shape ? A : B`. The `infer` keyword declares a type variable to be captured from the matched shape, which turns the branch into an extractor. This is how the standard library builds its function utilities, and rebuilding them is the fastest way to understand them:

```ts
type MyReturnType<F> = F extends (...args: never[]) => infer R ? R : never;
type MyParameters<F> = F extends (...args: infer P) => unknown ? P : never;
type MyAwaited<T> = T extends PromiseLike<infer U> ? MyAwaited<U> : T;

declare function fetchBalance(id: string): Promise<{ minor: bigint }>;
type Balance = MyAwaited<MyReturnType<typeof fetchBalance>>;
type FetchArgs = MyParameters<typeof fetchBalance>;

const balance: Balance = { minor: 900n };
const args: FetchArgs = ["acc-1"];
console.log(balance.minor.toString(), args[0]);
```

Expected output

```text
900 acc-1
```

Why it works this way: `MyReturnType` matches any function shape and binds `R` to its return type. `MyParameters` binds `P` to the whole parameter tuple, preserving order, optionality, and labels. `MyAwaited` recurses, because a promise can resolve to another promise and the useful type is the fully unwrapped value. Recursion needs a base case, here the branch where `T` is not promise-like, and the compiler enforces a maximum instantiation depth, so an unbounded recursive type fails with an error rather than hanging.

`infer` can also carry its own constraint, as in `T extends readonly [infer Head extends string, ...unknown[]] ? Head : never`, which extracts and validates in one step.

Distribution deserves a deliberate decision every time. When the checked type is a naked type parameter, the conditional evaluates once per union member and unions the results. That is right for `Exclude`-style filtering and wrong when the question is about the union as a whole, such as checking whether a type is `never`. Wrapping both sides in tuples, `[T] extends [never]`, disables distribution. Forgetting this is the most common conditional-type bug: `T extends never ? true : false` distributes over the empty union and produces `never`, not `true`.

Conditional types also express relationships overloads cannot, such as a return type depending on a literal flag. Use them at API boundaries where the dependency is real, and keep the implementation behind a simpler internal signature, because every conditional in a public signature becomes part of the error messages callers must read.

> **Interview Question** How do you extract a promise's resolved type? **Model answer** Match it against `PromiseLike<infer U>` in a conditional type and recurse if nested promises should unwrap fully, as `Awaited` does.

### Task: extract both sides of a Result

Given the chapter project's `Result<Value, ErrorValue>`, write `ResultValue<R>` and `ResultError<R>` using `infer`, then prove them on `Result<number, "not_found">`. Difficulty: Medium.

## Mapped types in depth: modifiers and key remapping

A mapped type iterates over a union of keys and builds an object type. The modifiers are where the power is: `readonly` and `?` can be added or removed with `+` and `-` prefixes, and the `as` clause can rename or filter keys during iteration. Rebuilding the standard utilities shows all three mechanisms at once:

```ts
type MyPartial<T> = { [K in keyof T]?: T[K] };
type MyRequired<T> = { [K in keyof T]-?: T[K] };
type MyReadonly<T> = { readonly [K in keyof T]: T[K] };
type Mutable<T> = { -readonly [K in keyof T]: T[K] };
type MyPick<T, K extends keyof T> = { [P in K]: T[P] };
type MyOmit<T, K extends keyof T> = MyPick<T, Exclude<keyof T, K>>;
type MyRecord<K extends string, V> = { [P in K]: V };

type Account = { readonly id: string; balanceMinor: number; note?: string };
type DraftAccount = Mutable<MyPartial<Account>>;
type PublicAccount = MyOmit<Account, "note">;

const draft: DraftAccount = {};
const pub: PublicAccount = { id: "acc-1", balanceMinor: 500 };
console.log(Object.keys(draft).length, pub.id);
```

Expected output

```text
0 acc-1
```

Key remapping with `as` filters by mapping unwanted keys to `never`, which removes them from the result. That enables derivations such as keeping only the string-valued properties:

```ts
type StringKeys<T> = {
  [K in keyof T as T[K] extends string ? K : never]: T[K];
};
type Profile = { name: string; age: number; email: string };
type TextProfile = StringKeys<Profile>;
const text: TextProfile = { name: "Assem", email: "a@example.com" };
console.log(text.name, text.email);
```

Expected output

```text
Assem a@example.com
```

Two subtleties decide whether a mapped type behaves. A homomorphic mapped type, written directly over `keyof T`, preserves array and tuple structure and copies modifiers from the source; mapping over a separate key union does not. That is why `MyPartial` over a tuple keeps it a tuple. Also, `keyof` can include symbol and number keys, so a template literal key transformation needs `string & K` to state that only string keys participate.

In application code, use the built-in utilities rather than these rebuilds. The rebuilds exist so the built-ins stop being magic: when `Omit` behaves unexpectedly, for example by not distributing over a union the way callers expect, you can reason from the mechanism instead of guessing.

### Task: build a distributive Omit

Write `DistributiveOmit<T, K extends keyof T>` that distributes over union members before omitting, and prove it on a two-variant event union. Hint: the conditional must check a naked `T`. Difficulty: Hard.

## Template literal types in depth

Template literal types compose string literal unions, and each placeholder distributes over its union, so `` `${Resource}.${Action}` `` with two resources and two actions produces four names. The intrinsic helpers `Uppercase`, `Lowercase`, `Capitalize`, and `Uncapitalize` transform literal types. The same mechanism can parse structure out of a literal, which is how typed routers infer parameters from a path string:

```ts
type RouteParams<Path extends string> =
  Path extends `${string}:${infer Param}/${infer Rest}`
    ? Param | RouteParams<`/${Rest}`>
    : Path extends `${string}:${infer Param}`
      ? Param
      : never;

type Params = RouteParams<"/users/:userId/posts/:postId">;
const params: Record<Params, string> = { userId: "u-1", postId: "p-9" };
console.log(params.userId, params.postId);
```

Expected output

```text
u-1 p-9
```

Why it works this way: the first pattern captures the text after the first colon up to the next slash as `Param`, then recurses on the remainder. The second pattern handles a trailing parameter with no following slash. The result is the union `"userId" | "postId"`, and `Record` turns it into an object type that requires both keys, so a handler cannot forget a parameter the route declares.

The cost is union size. Each placeholder multiplies the result count, so three unions of ten members create a thousand-member union, which slows checking and produces unreadable errors. Keep template literal types for genuinely finite protocols: event names, route patterns, and header names. A string from a user or network payload is not a literal union, and no template type validates it at runtime; parse it first.

A typed event emitter combines these pieces and tests whether they fit together:

```ts
type Events = {
  "account.created": { id: string };
  "transfer.completed": { id: string; amountMinor: bigint };
};

class Emitter<Map extends Record<string, unknown>> {
  private readonly handlers = new Map<keyof Map, Array<(payload: never) => void>>();

  on<Name extends keyof Map>(name: Name, handler: (payload: Map[Name]) => void): void {
    const list = this.handlers.get(name) ?? [];
    list.push(handler as (payload: never) => void);
    this.handlers.set(name, list);
  }

  emit<Name extends keyof Map>(name: Name, payload: Map[Name]): void {
    for (const handler of this.handlers.get(name) ?? []) {
      (handler as (payload: Map[Name]) => void)(payload);
    }
  }
}

const emitter = new Emitter<Events>();
emitter.on("transfer.completed", (event) => {
  console.log(event.id, event.amountMinor.toString());
});
emitter.emit("transfer.completed", { id: "tx-1", amountMinor: 250n });
```

Expected output

```text
tx-1 250
```

The public signatures are fully checked: a misspelled event name or wrong payload shape fails at compile time. Inside, one contained assertion bridges the heterogeneous handler storage. Keep such assertions private and narrow, surrounded by checked signatures, rather than leaking `any` to callers.

## Testing types and knowing when to stop

Type-level code needs tests like runtime code, but the assertions run in the compiler. The standard trick is an `Equal` helper that checks exact type identity, including modifiers, plus an `Expect` wrapper that only accepts `true`:

```ts
type Equal<A, B> =
  (<T>() => T extends A ? 1 : 2) extends <T>() => T extends B ? 1 : 2
    ? true
    : false;
type Expect<T extends true> = T;

type CheckPick = Expect<Equal<MyPick<Account, "id">, { readonly id: string }>>;
type CheckParams = Expect<Equal<Params, "userId" | "postId">>;

// @ts-expect-error a plain string is not a checked account id shape
const badAccount: Account = { id: 42, balanceMinor: 1 };

console.log("type checks compiled");
```

Expected output

```text
type checks compiled
```

Why it works this way: comparing two generic function signatures detects differences mutual assignability misses, such as `readonly` modifiers. `@ts-expect-error` asserts the next line must fail; if a refactor makes it compile, the directive itself becomes an error, so negative tests cannot silently rot. Vitest's `expectTypeOf`, used by the chapter project, does the same job with friendlier messages. Either way, test the public type contract, including one case that must not compile.

Decision reasoning for stopping: a type-level abstraction earns its place when it prevents a real class of caller mistakes, derives a shape that would otherwise drift, or encodes a protocol the runtime already enforces. Warning signs are conditionals nested three levels deep in a public signature, inference silently falling back to `unknown`, and callers asserting around your types. When callers assert around a type, it has stopped protecting them and started taxing them. Simplify the signature, or hide complexity in a named helper with type tests.

> **Idiomatic way** Expose simple call signatures, hide type machinery behind named helpers, and give every clever helper a type test that states its contract in one line.

## Chapter project: Result and Money library

Follow [the complete specification](../../solutions/ch15/project/README.md) to implement Result and checked branded Money. It includes type tests and an executable reference solution.

## Recap

- Generics preserve a relation chosen by the caller.
- Constraints limit a generic to the operations the implementation needs.
- keyof and indexed access connect keys to their value types.
- Conditional types and infer extract and transform type structure.
- Naked type parameters distribute conditional types over unions.
- Mapped and template literal types derive static protocol shapes.
- Brands reduce accidental mixing but cannot validate runtime data.
- Keep advanced types readable and expose simple call signatures.

## Self-check quiz

1. Predict the output of the distributed element example.
2. What does Key extends keyof T guarantee?
3. How can you prevent a conditional type from distributing?
4. Why is a brand not runtime validation?
5. What should Money serialize as in JSON?

<details><summary>Answers</summary>

1. USD,EUR,7,8.
2. Key is one of T's keys, so T[Key] is a valid indexed access.
3. Wrap the checked type parameter in a tuple on the extends left side.
4. Brands are erased static distinctions and assertions can forge them.
5. A decimal string for its bigint minor units plus explicit currency metadata.

</details>

## Extended self-check

1. Why is a type parameter that appears only once usually a smell?
2. What does `[T] extends [never]` do that `T extends never` does not?
3. Why does `Omit` behave unexpectedly on a discriminated union?
4. How does `@ts-expect-error` keep a negative type test honest?

<details><summary>Answers</summary>

1. It connects no two positions, so it acts as an unchecked assertion by the caller.
2. The tuple wrapping prevents distribution, so the whole union, including `never`, is tested at once.
3. `Omit` is `Pick` over `Exclude<keyof T, K>`, and `keyof` of a union is the intersection of member keys, so variants are not processed separately.
4. If the line ever compiles, the directive itself errors, so the test cannot silently stop proving rejection.

</details>

## Further reading

- [TypeScript Handbook: generics](https://www.typescriptlang.org/docs/handbook/2/generics.html), [conditional types](https://www.typescriptlang.org/docs/handbook/2/conditional-types.html), and [mapped types](https://www.typescriptlang.org/docs/handbook/2/mapped-types.html).
- [Utility types](https://www.typescriptlang.org/docs/handbook/utility-types.html) and [template literal types](https://www.typescriptlang.org/docs/handbook/2/template-literal-types.html).
- [TypeScript compiler performance guidance](https://github.com/microsoft/TypeScript/wiki/Performance).
- [ECMAScript types](https://tc39.es/ecma262/) and [MDN JavaScript types](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Data_structures) for runtime representation.
