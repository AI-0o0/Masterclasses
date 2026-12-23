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

## Further reading

- [TypeScript Handbook: generics](https://www.typescriptlang.org/docs/handbook/2/generics.html), [conditional types](https://www.typescriptlang.org/docs/handbook/2/conditional-types.html), and [mapped types](https://www.typescriptlang.org/docs/handbook/2/mapped-types.html).
- [Utility types](https://www.typescriptlang.org/docs/handbook/utility-types.html) and [template literal types](https://www.typescriptlang.org/docs/handbook/2/template-literal-types.html).
- [TypeScript compiler performance guidance](https://github.com/microsoft/TypeScript/wiki/Performance).
- [ECMAScript types](https://tc39.es/ecma262/) and [MDN JavaScript types](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Data_structures) for runtime representation.
