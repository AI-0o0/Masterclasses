# 14 · Functions, Objects, Classes, and Enums in TypeScript

## Overview

TypeScript puts types on JavaScript's functions, objects, and class syntax. These types make APIs clearer, but they still compile to JavaScript behavior. This chapter also explains variance, which predicts when generic containers and callbacks can safely be substituted.

## Learning objectives

- Type callbacks, overloads, rest parameters, and explicit this parameters.
- Choose among index signatures, Record, and Map.
- Use class modifiers, abstract classes, implements, and override appropriately.
- Compare TypeScript private with JavaScript #private.
- Choose literal unions over enums when they create a simpler runtime contract.
- Explain covariance, contravariance, invariance, and common unsound holes.

## Functions and callback types

Function types describe parameters and results. Overloads give callers several supported signatures while one implementation handles the cases. A this parameter is erased syntax that tells the checker how a function must be called. Rest parameters collect trailing arguments into an ordinary array.

```text
caller arguments ─► overload signature selection ─► one implementation
callback input    ─► consumer of a value
callback result   ─► producer of a value
```

### Predict the output 1

```ts
function label(id: string): string;
function label(id: number): string;
function label(id: string | number): string {
  return "payment-" + id;
}
console.log(label(31), label("32"));
```

<details><summary>Answer and reasoning</summary>

payment-31 payment-32. Overloads affect which calls are accepted statically. One implementation executes and string concatenation converts the number.

</details>

### Predict the output 2

```ts
function total(first: number, ...rest: number[]): number {
  return [first, ...rest].reduce((sum, value) => sum + value, 0);
}
console.log(total(4, 5, 6));
```

<details><summary>Answer and reasoning</summary>

15. JavaScript receives the first argument separately and the rest parameter as an array of remaining arguments.

</details>

### Predict the output 3

```ts
type Account = { owner: string };
type Dog = Account & { bark(): string };
const acceptsAccount = (account: Account) => account.owner;
const acceptsDog: (dog: Dog) => string = acceptsAccount;
console.log(acceptsDog({ owner: "Mina", bark: () => "woof" }));
```

<details><summary>Answer and reasoning</summary>

Mina. A function that can accept any Account can safely handle a Dog, which has all Account fields. Function parameter types are checked contravariantly under strictFunctionTypes for function properties.

</details>

### Task: type a callback boundary

Define a callback for completed payment notifications and make a function that accepts it. Ensure the callback's input is readonly. Difficulty: Easy. Reference: [callback task](../../solutions/ch14/tasks/callbacks.md).

## Assignability and variance

Variance describes how assignability changes when a type parameter changes. A readonly producer is covariant: producing Dogs can be used where producing Animals is expected. A consumer is contravariant: a function able to consume any Animal can stand in for one expected to consume Dogs. A mutable read/write cell needs both directions and is generally invariant.

```text
producer: Dog ──assign to──► producer: Animal   covariance
consumer: Animal ──assign to► consumer: Dog      contravariance
reader + writer: Dog ──?──► reader + writer: Animal invariant
```

### Predict the output 1

```ts
type Animal = { name: string };
type Dog = Animal & { bark(): string };
const formatAnimal = (animal: Animal) => animal.name.toUpperCase();
const formatDog: (dog: Dog) => string = formatAnimal;
console.log(formatDog({ name: "Rex", bark: () => "woof" }));
```

<details><summary>Answer and reasoning</summary>

REX. The callback only consumes an Animal, so it can safely accept a Dog. Contravariance reverses the parameter direction.

</details>

### Predict the output 2

```ts
const dogNames: readonly string[] = ["Rex"];
const animalNames: readonly (string | number)[] = dogNames;
console.log(animalNames[0]);
```

<details><summary>Answer and reasoning</summary>

Rex. A readonly array only produces values, so its element type is covariant. The runtime array is unchanged.

</details>

### Predict the output 3

```ts
const dogs: Dog[] = [{ name: "Rex", bark: () => "woof" }];
const animals: Animal[] = dogs;
animals.push({ name: "cat" });
console.log(dogs[1]?.name);
```

<details><summary>Answer and reasoning</summary>

cat. TypeScript permits this array covariance hole. The alias permits writing an Animal into an array that was originally typed Dog[]. The optional read avoids an unchecked-index error, but the runtime object is still not a Dog.

</details>

The experiment demonstrates callback contravariance with an Animal handler assigned where a Dog handler is required.

<!-- source-file: solutions/ch14/examples/variance/run.ts -->

```ts
type Animal = { name: string };
type Dog = Animal & { bark(): string };
const formatAnimal = (animal: Animal) => animal.name.toUpperCase();
const formatDog: (dog: Dog) => string = formatAnimal;
const dog: Dog = { name: "Rex", bark: () => "woof" };
console.log(formatDog(dog));
```

Expected output

```text
REX
```

TypeScript intentionally permits unsound constructs for JavaScript compatibility and usability. Method parameter positions are bivariant in some structural comparisons, mutable arrays are covariant, unchecked indexed reads are historically permissive unless noUncheckedIndexedAccess is enabled, and assertions or any can bypass proof. Generic in/out annotations can document and constrain variance relationships, but they do not make runtime values immutable.

> **Common misconception** If a typechecks, the value is guaranteed safe at runtime. TypeScript's type system is intentionally not fully sound.

> **Interview Question** Why is a Dog producer assignable to an Animal producer? **Model answer** A consumer can safely read every Dog as an Animal, so the produced subtype flows in the same direction.

> **Interview Question** Why does callback parameter variance reverse? **Model answer** A function with a broader accepted input can safely replace a function expected to accept a narrower input. A narrower-only function could reject values the caller is permitted to send.

> **Interview Question** Why is a mutable box invariant? **Model answer** It both produces and consumes T. Covariance could allow reading the wrong subtype, while contravariance could allow writing a value the original box cannot hold.

### Task: find an unsafe substitution

Compare a readonly collection, mutable array, and a callback accepting Animal. Mark which direction is safe and give a concrete mutation counterexample for one rejected or unsound assignment. Difficulty: Hard. Reference: [variance task](../../solutions/ch14/tasks/variance.md).

## Objects, maps, classes, and enums

An index signature describes open string or number keys. Record is a mapped type for a known key set. Map is a runtime collection with arbitrary keys, predictable insertion order, and explicit mutation methods. A class parameter property creates a field from a constructor parameter. public/private/protected are TypeScript access checks; JavaScript #private fields create runtime-enforced private slots. abstract classes can share implementation. implements checks a class shape but does not change emitted runtime inheritance.

override marks an intentional base-member replacement and noImplicitOverride catches accidental signature drift. Declaration merging allows some interfaces and namespaces to combine, which is useful for ecosystem augmentation but can obscure ownership. Prefer a string-literal union for closed protocol states because it has no enum runtime object. Numeric and string enums emit runtime objects. const enum can inline values and creates cross-build compatibility concerns.

unique symbol gives a symbol a distinct static identity. A method returning this preserves the most-derived builder type across fluent calls.

<!-- source-file: solutions/ch14/examples/this-builder/run.ts -->

```ts
class QueryBuilder {
  private fields: string[] = [];
  select(field: string): this {
    this.fields.push(field);
    return this;
  }
  build(): string {
    return this.fields.join(",");
  }
}
console.log(new QueryBuilder().select("id").select("status").build());
```

Expected output

```text
id,status
```

> **Rule of Thumb** Use Map when keys are dynamic and a literal union when keys are a fixed protocol. Use a class when runtime identity or behavior matters, not merely to group data.

### Task: choose a representation

Model a fixed set of payment states and a dynamic set of account IDs. Choose union/Record/Map for each and explain the runtime needs. Difficulty: Medium. Reference: [collections task](../../solutions/ch14/tasks/collections.md).

## Chapter project: typed event bus

Implement a generic event bus whose event key determines its payload type. Follow [the full project spec](../../solutions/ch14/project/README.md), then add compile-time invalid-call checks.

## Recap

- Overloads shape callers while one implementation handles runtime behavior.
- Function parameters and results have different variance directions.
- Readonly producers are often covariant, consumers contravariant, and mutable read/write containers invariant.
- TypeScript has known unsound holes, so strict settings and runtime validation remain important.
- Record, index signatures, and Map solve different key-set problems.
- TypeScript access modifiers erase; #private remains runtime-enforced.
- Literal unions are often simpler than enums for closed protocols.
- Returning this preserves fluent subclass types.

## Self-check quiz

1. Predict the output of formatDog for Rex.
2. What unsafe value can array covariance place inside dogs?
3. Why are function parameters contravariant?
4. Which privacy mechanism survives JavaScript execution?
5. When is Map preferable to Record?

<details><summary>Answers</summary>

1. REX.
2. An Animal that is not a Dog, such as { name: "cat" }.
3. A broader-accepting function can handle every value a narrower caller sends.
4. JavaScript's #private field syntax.
5. When keys are dynamic, may be non-string values, or the runtime needs Map operations and insertion ordering.

</details>

## Further reading

- [TypeScript Handbook: functions](https://www.typescriptlang.org/docs/handbook/2/functions.html), [classes](https://www.typescriptlang.org/docs/handbook/2/classes.html), and [generics](https://www.typescriptlang.org/docs/handbook/2/generics.html).
- [TypeScript FAQ on variance](https://github.com/microsoft/TypeScript/wiki/FAQ#what-is-type-variance).
- [MDN classes](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Classes) and [Map](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Map).
- [ECMAScript class semantics](https://tc39.es/ecma262/#sec-class-definitions) and [Node.js TypeScript runtime guide](https://nodejs.org/api/typescript.html).
