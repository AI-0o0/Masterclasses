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

A `.d.ts` file describes the static surface of JavaScript that already exists: exported values, parameter and return types, overloads, and module shapes. It emits no JavaScript and cannot create a missing runtime export. Packages may ship declarations beside their implementation or rely on `@types/*`. An ambient declaration can describe an untyped dependency; module augmentation adds declarations to an existing module. Both are promises to the compiler, so a declaration that does not match runtime behavior can make an unsafe program look correct.

```text
                    package.json exports
                   /                    \
        type checker                    Node runtime
        reads .d.ts                     loads .js/.mjs/.cjs
             |                                |
        static contract                 actual behavior
             \____________ must agree _______/
```

The resolver follows the importing file's module kind and the package's `exports` conditions. `node16`/`nodenext` model Node's dual ESM and CommonJS rules; `nodenext` tracks current Node semantics and is the course choice. `bundler` models bundler resolution, including extensionless relative imports, and is appropriate only when the emitted program is actually consumed by a bundler. With NodeNext ESM, write the emitted `.js` extension in a TypeScript relative import (`./format.js` when the source is `format.ts`). The TypeScript resolver maps that specifier back to the source during checking; emitted JavaScript then contains the path Node can load.

### Predict the output 1

```ts
interface Receipt {
  id: string;
}
type ReceiptId = Receipt["id"];
console.log(typeof "rcpt-8" as ReceiptId);
```

<details><summary>Answer and step-by-step reasoning</summary>

It prints `string`. First, `Receipt` and `ReceiptId` are erased. The `as ReceiptId` assertion is also erased. The remaining expression is the JavaScript `typeof "rcpt-8"`, which evaluates to the string `"string"`.

</details>

### Predict the output 2

```ts
import { formatId } from "./format-id.js";
console.log(formatId("tx-9"));
```

`format-id.ts` exports `formatId(id: string) { return "<" + id + ">"; }`.

<details><summary>Answer and step-by-step reasoning</summary>

It prints `<tx-9>`. The source file is TypeScript, but NodeNext resolves the `.js` specifier to `format-id.ts` for checking. The emitted import remains `./format-id.js`; after compilation, that file exists and Node loads it. The extension describes the runtime artifact, not the source extension.

</details>

### Predict the output 3

```ts
import type { ChargeRequest } from "legacy-payment-sdk";
import { charge } from "legacy-payment-sdk";
console.log(await charge({ amountMinor: 500, reference: "order-7" }));
```

Assume the declaration says `charge(request: ChargeRequest): Promise<{ receipt: string }>` and the package's actual ESM entry returns `{ receipt: "pay-7" }`.

<details><summary>Answer and step-by-step reasoning</summary>

It prints `{ receipt: 'pay-7' }` in Node's object inspection format. The `import type` is erased and cannot load the package. The value import remains and Node executes the package. The declaration helps validate the call at compile time but does not supply `charge` or guarantee the implementation matches its declaration.

</details>

<!-- source-file: solutions/ch16/examples/declarations/run.ts -->

```ts
interface PaymentReceipt {
  readonly receipt: string;
}

type ReceiptId = PaymentReceipt["receipt"];
const receipt: PaymentReceipt = { receipt: "pay-7" };
console.log(receipt.receipt, typeof receipt.receipt satisfies ReceiptId);
```

Expected output

```text
pay-7 string
```

This small experiment has a runtime object and compile-time-only interface/type. For a real ambient declaration experiment, inspect `types/legacy-payment-sdk.d.ts` in the chapter project: its function signature enables checking, but the declaration itself emits no JavaScript. A consumer still needs the actual package implementation at runtime.

> **Common misconception** A declaration file installs or polyfills a JavaScript API. It only tells the checker what to expect.

> **Idiomatic way** Prefer declarations shipped by the package. Add or augment declarations only when you can verify the runtime contract, and keep ambient declarations narrowly scoped.

> **Interview Question** What does a `.d.ts` file do at runtime? **Model answer** Nothing. It is consumed by TypeScript for static checking and has no emitted implementation.

> **Interview Question** Why does NodeNext source code often import `./thing.js` when the source is `thing.ts`? **Model answer** TypeScript resolves the specifier against source files while preserving the emitted `.js` path that Node will load.

> **Interview Question** What is the danger of an inaccurate declaration? **Model answer** It can make the checker accept calls that fail or behave differently at runtime because declarations are trusted contracts, not runtime validation.

> **Interview Question** When should a module augmentation be used? **Model answer** When the runtime module really has the added behavior and the consumer needs the static type to reflect that existing behavior.

### Runnable resolver experiment

<!-- source-file: solutions/ch16/examples/node-resolution/run.ts -->

```ts
import { describeResolution } from "./format-id.js";

console.log(describeResolution("NodeNext-style .js specifier"));
```

Expected output

```text
resolved through NodeNext-style .js specifier
```

Run `npx tsx solutions/ch16/examples/node-resolution/run.ts` from the repository root, then inspect the import specifier. `tsx` resolves the source during development; `tsc` emits JavaScript preserving the `.js` specifier for Node. The helper is in `format-id.ts` beside the runner.

> **Common misconception** If a bundler accepts an import, Node must accept it too. Extension rewriting and package conditions differ by host.

> **Idiomatic way** Match `module` and `moduleResolution` to production, then execute a build with the production Node version as part of verification.

> **Interview Question** What does `exports` control? **Model answer** It defines package entry points and conditional targets available to importers; TypeScript and Node use conditions appropriate to their resolution context.

> **Interview Question** How do `node16` and `nodenext` differ from `bundler`? **Model answer** The Node modes model Node's ESM/CJS rules and runtime constraints. Bundler mode assumes a bundler handles resolution details and permits patterns that direct Node may reject.

> **Interview Question** Why can TypeScript compile while Node fails to import? **Model answer** Type resolution and runtime loading are separate operations; the selected declaration may not match the actual conditional export or emitted module format.

### ESM and CommonJS interop

CommonJS exposes a value through `module.exports`; ESM exposes named bindings and a default export according to its module record. Node supports interop, but the boundary does not guarantee that every shape maps cleanly. In ESM, `createRequire(import.meta.url)` is the explicit way to call `require` for a CommonJS dependency. A default import from CommonJS is the most predictable import form because Node maps it to the CommonJS `module.exports` value. Named exports from CommonJS may be inferred from source patterns and should not be treated like native, live ESM bindings. Check a dependency's documented export shape and test the built output.

```text
ESM importer ──default import──► CommonJS module.exports value
     │
     └── createRequire(import.meta.url) ──► require-compatible loading
```

### Predict the output 1

```js
// legacy.cjs: module.exports = { status: "ready" };
import legacy from "./legacy.cjs";
console.log(legacy.status);
```

<details><summary>Answer and step-by-step reasoning</summary>

It prints `ready`. Node loads the CommonJS file, whose exported value is the object assigned to `module.exports`. The ESM default import refers to that value. This differs from a native ESM file's declared default export, even though the import syntax looks the same.

</details>

### Predict the output 2

```js
// legacy.cjs: module.exports = { status: "ready" };
import { createRequire } from "node:module";
const require = createRequire(import.meta.url);
console.log(require("./legacy.cjs").status);
```

<details><summary>Answer and step-by-step reasoning</summary>

It prints `ready`. `createRequire` creates a CommonJS-style loader anchored at this ESM module's URL. Calling it returns the CommonJS `module.exports` object, and `.status` reads its property.

</details>

### Predict the output 3

```js
// legacy.cjs: module.exports = { status: "ready" };
import { status } from "./legacy.cjs";
console.log(status);
```

<details><summary>Answer and step-by-step reasoning</summary>

Do not rely on a portable output: Node's named-export detection for CommonJS is heuristic and depends on recognizable export assignments. The reliable contract in this example is the default import or `createRequire`, both of which read `module.exports`. When a package documents a named ESM export, use its actual ESM conditional export instead of assuming CommonJS properties become ESM bindings.

</details>

<!-- source-file: solutions/ch16/examples/cjs-interop/run.ts -->

```ts
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const legacy = require("./legacy.cjs") as { readonly status: string };
console.log(legacy.status);
```

Expected output

```text
ready
```

The assertion in this isolated interop experiment describes a known local fixture; it is not appropriate for unchecked HTTP or configuration data. The chapter project handles untrusted network JSON with runtime parsing instead.

> **Common misconception** CommonJS named properties are guaranteed to behave as live ESM named exports. Node's interop analysis is not equivalent to native ESM bindings.

> **Idiomatic way** Prefer the package's documented ESM entry in ESM applications. When loading a known CommonJS module, use its default export or `createRequire`, and verify the compiled application in Node.

> **Interview Question** What is the CommonJS export value? **Model answer** The value of `module.exports`; `exports` is initially an alias, and reassigning `exports` alone does not replace `module.exports`.

> **Interview Question** How can ESM code call a CommonJS-only package with `require` semantics? **Model answer** Use `createRequire(import.meta.url)` from `node:module`.

> **Interview Question** Why are CommonJS named imports risky? **Model answer** They depend on Node's static detection of export patterns and are not native ESM live bindings; use the documented interop form or package ESM export.

## Type Erasure and Runtime Values

The TypeScript compiler removes types, interfaces, generic parameters, and type-only imports before JavaScript runs. It preserves runtime declarations and expressions. Runtime validation is separate: the compiler cannot inspect a JSON payload after erasure.

```text
TypeScript source
   ├── types, interfaces, annotations ──► checker only; erased
   └── values and expressions ──────────► JavaScript output; executed
```

### Predict the output 1

```ts
const amount = 15;
type Amount = typeof amount;
console.log(amount * 2);
```

<details><summary>Answer and reasoning</summary>

It prints `30`. First, `typeof amount` is the type-query operator because it appears after the colon in a type alias. The alias is erased. The runtime expression is `amount * 2`, so JavaScript multiplies 15 by 2.

</details>

### Predict the output 2

```ts
const typeOnly = "ledger";
console.log(typeOnly.toUpperCase());
```

<details><summary>Answer and reasoning</summary>

It prints `LEDGER`. First, `typeOnly` is an ordinary `const`, so it survives compilation. Then JavaScript calls `toUpperCase`. A type-only import would disappear, but this value declaration is not type-only.

</details>

### Predict the output 3

```ts
type Deferred<T> = Promise<T>;
const result: Deferred<number> = Promise.resolve(12);
console.log(await result);
```

<details><summary>Answer and reasoning</summary>

It prints `12`. First, the `Deferred` alias and annotation are erased. The `Promise.resolve(12)` call remains because it creates a runtime promise. Top-level `await` receives its fulfillment value, 12, which is passed to `console.log`.

</details>

<!-- source-file: solutions/ch16/examples/compiler-erasure/run.ts -->

```ts
type TransferState = "queued" | "settled";
const state: TransferState = "settled";
console.log(state);
```

Expected output

```text
settled
```

> **Common misconception** TypeScript types are runtime checks or runtime metadata. Ordinary type annotations do not validate values and do not appear in emitted JavaScript.

> **Idiomatic way** Keep compile-time types for trusted internal flow and add runtime schemas at untrusted boundaries such as HTTP, environment variables, files, and queues.

> **Interview Question** What does type erasure mean? **Model answer** TypeScript-only syntax is removed during emit; the resulting JavaScript has no automatic knowledge of those types.

> **Interview Question** Does `response.json() as Transfer` verify the payload? **Model answer** No. The assertion is erased and changes only what the checker assumes. Parse the unknown payload at runtime.

> **Interview Question** Which TypeScript constructs normally survive as runtime code? **Model answer** JavaScript values and expressions such as variables, functions, classes, and calls; type aliases, interfaces, annotations, and type-only imports are erased.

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

Conceptually, the compiler processes a project through parsing (source to syntax trees), binding (names and scopes), checking (types and relationships), and optionally emitting (JavaScript, declarations, and maps). `tsc --noEmit` still parses, binds, and checks; it only skips output. Project references split a repository into buildable units with explicit dependencies. A referenced project typically emits declarations that consumers check against, while `tsc --build` builds stale dependencies in order and can reuse incremental state.

```text
app project ──references──► contracts project ──emits──► .d.ts boundary
    |                                                    |
    └──────── tsc --build checks/builds dependency graph ┘
```

This reduces repeated work and makes package boundaries visible, but does not make a badly shaped dependency graph fast by itself. Type-aware ESLint rules ask the TypeScript program for type information, so they can catch unsafe `any` flows and floating promises at additional CPU and memory cost. Measure before tuning. Keep included files narrow, avoid giant inferred unions and recursive conditional types when simpler interfaces work, and use project references where there are genuine package boundaries.

### Predict the output 1

```ts
type OnlyTypes = { count: number };
const count: OnlyTypes["count"] = 3;
console.log(count);
```

<details><summary>Answer and step-by-step reasoning</summary>

It prints `3`. Parsing and checking use `OnlyTypes` to validate the annotation. Emission removes the alias and annotation but leaves the initialized `count` value and `console.log`.

</details>

### Predict the output 2

```ts
const checked: number = 6;
console.log(checked * 7);
```

<details><summary>Answer and step-by-step reasoning</summary>

It prints `42`. `tsc --noEmit` would print nothing and produce no JavaScript, but it would still perform parsing, binding, and type checking. Running this emitted program executes the multiplication.

</details>

### Predict the output 3

```ts
type Box<T> = { value: T };
const box: Box<string> = { value: "ready" };
console.log(Object.keys(box).join(","));
```

<details><summary>Answer and step-by-step reasoning</summary>

It prints `value`. The generic type and annotation disappear; the runtime object has one own enumerable property named `value`. TypeScript types do not create metadata or object fields.

</details>

> **Common misconception** `--noEmit` means the compiler did no work. It suppresses output, not checking.

> **Idiomatic way** Use `tsc --build` with project references for actual package boundaries, and inspect build timings before adding compiler complexity.

> **Interview Question** What are the conceptual compiler stages? **Model answer** Parse source, bind declarations and scopes, check types, and optionally emit JavaScript/declarations/source maps.

> **Interview Question** What does a project reference provide? **Model answer** An explicit project dependency boundary that allows build mode to order work and consume declaration outputs.

> **Interview Question** Why can type-aware linting be slower than syntax-only linting? **Model answer** It needs the TypeScript program and type checker to resolve semantic information for rules.

> **Interview Question** What is a useful first response to slow typechecking? **Model answer** Measure and inspect the project graph and included files, then reduce unnecessary cross-project visibility or pathological type complexity rather than weakening checks blindly.

typescript-eslint offers type-aware rules that can catch unsafe any flows, floating promises, and misused promise values. These checks use type information and can cost more CPU. Keep dependencies on types accurate and use editor and CI measurements. Read diagnostics from the innermost cause outward: inspect the expected type, inferred type, and the expression where they diverge. Avoid “fixing” errors with any, broad assertions, or non-null assertions. Over-typing every intermediate local can also obscure useful inference.

### Task: diagnose an error without casting

Take a diagnostic from the project and write the expected and inferred types in plain language. Fix the data flow or add a runtime check instead of using `as unknown as`. Difficulty: Hard. Reference: [diagnostics task](../../solutions/ch16/tasks/diagnostics.md).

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
