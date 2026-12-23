# 16 · TypeScript in the Real World

## Overview

Real services consume untyped data, third-party declarations, and modules built with different systems. This chapter connects TypeScript to package boundaries, runtime schemas, project references, diagnostics, and maintainable compiler performance.

## Learning objectives

- Explain how declaration files describe JavaScript packages.
- Choose NodeNext or bundler module resolution based on the runtime.
- Avoid common ESM/CommonJS interop mistakes.
- Type async code and catch values as unknown.
- Validate JSON at runtime with Zod and infer types from schemas.
- Use strict lint rules without over-typing or assertion abuse.
- Recognize project references and type-check performance tradeoffs.

## Declarations and module resolution

A .d.ts file describes a module's static API and emits no JavaScript. Packages may ship declarations or rely on @types packages. An ambient declaration can describe an untyped dependency. Module augmentation extends an existing declaration, such as adding a tenant field to Express Request. The augmentation must be included by the consuming TypeScript project and must match the package's actual runtime behavior.

```text
consumer source ──module specifier──► package exports map
       │                                     │
       └── TypeScript resolver checks types  └── runtime loads JS target
```

### Predict the output 1

```ts
const amount = 15;
type Amount = typeof amount;
console.log(amount * 2);
```

<details><summary>Answer and reasoning</summary>

30. typeof in a type position captures a static type, while the runtime typeof operator is absent from this example. The emitted JavaScript multiplies the number.

</details>

### Predict the output 2

```ts
const typeOnly = "ledger";
console.log(typeOnly.toUpperCase());
```

<details><summary>Answer and reasoning</summary>

LEDGER. The variable exists at runtime. A type-only import would be erased, but ordinary values remain.

</details>

### Predict the output 3

```ts
type Deferred<T> = Promise<T>;
const result: Deferred<number> = Promise.resolve(12);
console.log(await result);
```

<details><summary>Answer and reasoning</summary>

12. Deferred is a type alias erased from the output. The Promise is a real JavaScript value and await receives its fulfillment value.

</details>

NodeNext models Node's package type, exports conditions, and file extensions. In Node ESM, source imports commonly name the emitted .js extension so emitted files resolve. bundler resolution assumes a bundler handles paths and package conditions. node16 is a Node-aware older mode with paired module rules. Declaration files must match the JavaScript actually published by a package.

> **Common misconception** A module import that bundler accepts will necessarily run directly in Node. Different resolvers recognize different extension and package behaviors.

> **Idiomatic way** Use NodeNext for a Node service and test the emitted JavaScript with the same Node major release used in deployment.

> **Interview Question** What is in a declaration file? **Model answer** Static descriptions of runtime exports, generics, overloads, and module shapes. It contains no implementation code for the runtime.

> **Interview Question** Why can ESM/CommonJS interop fail despite successful typechecking? **Model answer** The type resolver can find declarations while the runtime loads a different conditional export shape or cannot interpret the emitted import form.

> **Interview Question** When is bundler resolution appropriate? **Model answer** When a bundler is the actual module host and owns extension rewriting and package-condition resolution.

### Task: declaration and resolver check

Inspect a package export map and identify the declarations and runtime entry selected by Node and the type checker. Hint: compare exports conditions and emitted extensions. Difficulty: Medium. Reference: [resolution task](../../solutions/ch16/tasks/resolution.md).

## Async errors, JSON, and runtime validation

The value caught by catch is unknown because JavaScript can throw any value. Check whether it is an Error before reading message or stack. response.json() also returns untrusted data. Assign it to unknown and parse it. A schema can validate and transform input in one operation. This is the practical meaning of “parse, don't validate”: return a typed value that was constructed by the parser rather than retaining an unchecked input alongside a boolean claim.

<!-- source-file: solutions/ch16/examples/async-catch/run.ts -->

```ts
async function readTransfer(): Promise<string> {
  try {
    throw new Error("database unavailable");
  } catch (error: unknown) {
    return error instanceof Error
      ? "failed: " + error.message
      : "failed: unknown";
  }
}

console.log(await readTransfer());
```

Expected output

```text
failed: database unavailable
```

Zod infers the input and output types from the schema. Transforming PORT from string to number means z.input and z.output intentionally differ. A type assertion does not validate either the raw environment or a response body.

<!-- source-file: solutions/ch16/examples/config/run.ts -->

```ts
import { z } from "zod";

const configSchema = z.object({
  PORT: z
    .string()
    .regex(/^\d+$/)
    .transform(Number)
    .pipe(z.number().int().min(1).max(65_535)),
  NODE_ENV: z.enum(["development", "test", "production"]),
});
const config = configSchema.parse({ PORT: "4100", NODE_ENV: "test" });
console.log(config.PORT, config.NODE_ENV);
```

Expected output

```text
4100 test
```

> **Warning** Never return a type assertion as a substitute for validating JSON. A remote service can return a new shape without updating your source declaration.

> **Rule of Thumb** Parse at process, HTTP, database, file, and message boundaries. Inside a validated domain boundary, pass the parsed type.

> **Interview Question** Why is catch unknown? **Model answer** JavaScript throw accepts any value. unknown forces narrowing before code assumes an Error API.

### Task: validate an oversized amount safely

Parse a transfer response whose minor-unit amount exceeds Number.MAX_SAFE_INTEGER. Keep it as a decimal string through the JSON boundary and validate the currency literal. Difficulty: Medium. Reference: [validation task](../../solutions/ch16/tasks/validation.md).

## Project references, linting, and compiler performance

Project references split a large TypeScript repository into buildable projects with explicit dependencies. They help incremental builds and enforce package boundaries, but require correct declaration outputs and reference paths. Avoid a single giant project where every workspace sees every source file.

typescript-eslint offers type-aware rules that can catch unsafe any flows, floating promises, and misused promise values. These checks use type information and can cost more CPU. Keep dependencies on types accurate and use editor and CI measurements. Read diagnostics from the innermost cause outward: inspect the expected type, inferred type, and the expression where they diverge. Avoid “fixing” errors with any, broad assertions, or non-null assertions. Over-typing every intermediate local can also obscure useful inference.

### Task: diagnose an error without casting

Take a diagnostic from the project and write the expected and inferred types in plain language. Fix the data flow or add a runtime check instead of using as unknown as. Difficulty: Hard. Reference: [diagnostics task](../../solutions/ch16/tasks/diagnostics.md).

## Chapter project: validated config and transfer client

Implement the full project described in [the specification](../../solutions/ch16/project/README.md). It includes an ambient declaration, a Zod boundary, fake-fetch tests, and a strict TypeScript solution.

## Recap

- Declaration files describe JavaScript APIs but add no runtime code.
- NodeNext follows Node package and extension behavior.
- Bundler resolution is appropriate only when a bundler owns runtime resolution.
- Async catch values and parsed JSON should begin as unknown.
- Zod can validate and transform values while deriving input and output types.
- Project references create package boundaries and incremental build units.
- Type-aware lint catches unsafe promise and any patterns but has a performance cost.
- Fix the underlying type flow before reaching for assertions.

## Self-check quiz

1. Predict the output of the Deferred promise example.
2. What does .d.ts contribute at runtime?
3. Why can typechecking pass while an ESM/CJS import fails in Node?
4. What is the purpose of treating catch as unknown?
5. Why should response.json() not be asserted directly to a domain interface?

<details><summary>Answers</summary>

1. 12. The alias erases while the Promise remains a runtime value.
2. Nothing; it provides static declarations to the checker.
3. Type and runtime resolution can choose different package conditions or module forms.
4. JavaScript permits throwing arbitrary values, so the catch value must be narrowed.
5. The payload is untrusted and can differ from the declaration. Parse its shape first.

</details>

## Further reading

- [TypeScript Handbook: declaration files](https://www.typescriptlang.org/docs/handbook/declaration-files/introduction.html), [module theory](https://www.typescriptlang.org/docs/handbook/modules/theory.html), and [project references](https://www.typescriptlang.org/docs/handbook/project-references.html).
- [TypeScript module resolution](https://www.typescriptlang.org/docs/handbook/modules/reference.html) and [typescript-eslint](https://typescript-eslint.io/).
- [Zod documentation](https://zod.dev/) and [Node package documentation](https://nodejs.org/api/packages.html).
- [MDN JSON](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/JSON), [ECMAScript specification](https://tc39.es/ecma262/), and [javascript.info](https://javascript.info/).
