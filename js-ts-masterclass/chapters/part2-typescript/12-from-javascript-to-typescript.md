# 12 · From JavaScript to TypeScript

## Overview

TypeScript checks relationships between values before execution. It does not replace JavaScript or validate data arriving from a network. This chapter migrates a small JavaScript utility to a strict TypeScript project and explains which tool performs each stage.

## Learning objectives

- Distinguish static checks from JavaScript runtime behavior.
- Explain structural typing, type erasure, and TypeScript's intentional unsound edges.
- Describe parse, bind, check, and emit at a conceptual level.
- Configure NodeNext module resolution and every strict project flag.
- Choose tsc, tsx, a bundler, or native Node type stripping for a job.
- Migrate JavaScript gradually with allowJs and checkJs.

## Static types, runtime values, and erasure

JavaScript evaluates values at runtime. TypeScript analyzes source before execution and then emits JavaScript. Most type annotations are erased. A TypeScript assertion also emits no runtime check. Therefore request JSON, environment variables, database rows, and messages from a broker still need runtime validation.

```text
TypeScript source ──parse/bind/check──► diagnostics
       │                                  │
       └──────────────emit JS─────────────┘
                         │
                         ▼
                   JavaScript runtime
```

TypeScript is primarily structural: a value with the required members can be assigned even if it was declared in another module. JavaScript has dynamic runtime behavior, while TypeScript checks many uses statically. The checker is not fully sound. any, assertions, some variance rules, and unchecked indexing can allow a program that fails at runtime.

### Predict the output 1

~~~ts
type AccountId = string;
const accountId: AccountId = "ac-4";
console.log(typeof accountId, accountId);
~~~

<details><summary>Answer and reasoning</summary>

string ac-4. AccountId exists only to the checker. At runtime the value is an ordinary string.

</details>

### Predict the output 2

```ts
type HasName = { name: string };
const customer = { name: "Ada", internalId: 19 };
const view: HasName = customer;
console.log(view.name);
```

<details><summary>Answer and reasoning</summary>

Ada. Structural assignment asks whether the source has the required name property. Extra properties remain at runtime even when the variable is viewed through the narrower type.

</details>

### Predict the output 3

```ts
const raw: unknown = JSON.parse('{"amount":12}');
const asserted = raw as { amount: string };
console.log(typeof asserted.amount);
```

<details><summary>Answer and reasoning</summary>

number. The assertion changes only the checker's belief. JSON.parse created an object whose amount is still a number. A runtime schema must check before use.

</details>

The experiment is a real TypeScript file run through tsx. It prints the runtime typeof result and shows that aliases do not create runtime wrapper objects.

<!-- source-file: solutions/ch12/examples/erasure/run.ts -->

```ts
type PaymentId = string;
const paymentId: PaymentId = "pay-701";
console.log(typeof paymentId, paymentId);
```

Expected output

```text
string pay-701
```

Why it works this way: TypeScript is a source-language layer that emits ordinary JavaScript. This avoids requiring every JavaScript runtime to implement TypeScript's type system and keeps interoperation with JavaScript values direct. It also means compile-time declarations cannot validate untrusted data.

> **Common misconception** A TypeScript annotation sanitizes input. Types are erased, so input must be checked at runtime.

> **Rule of Thumb** Treat external data as unknown until a runtime check proves its shape.

### Task: find the runtime boundary

Take a JSON.parse result and identify which assumptions require validation before reading properties. Hint: compile-time assertions do not alter the parsed object. Difficulty: Easy. Reference: [boundary task](../../solutions/ch12/tasks/runtime-boundary.md).

## Compiler pipeline and tool responsibilities

At a high level, the compiler parses source into syntax trees, binds declarations into symbol tables, checks type relationships, then emits JavaScript and maps. tsc is the TypeScript compiler and type checker. tsx runs TypeScript in development with esbuild transformation, but does not replace a full tsc typecheck. A bundler transforms and combines a graph according to its own configuration. Node's native type stripping removes erasable type syntax while running supported TypeScript; it does not typecheck and does not implement transforms requiring runtime code generation such as enums or parameter properties.

### Predict the output 1

```ts
const amount: number = 8;
console.log(amount * 2);
```

<details><summary>Answer and reasoning</summary>

16. A compiler emits a JavaScript binding initialized with 8 and removes the type annotation. The runtime multiplies two numbers.

</details>

### Predict the output 2

```ts
const status = "pending" as const;
console.log(status.toUpperCase());
```

<details><summary>Answer and reasoning</summary>

PENDING. as const narrows the static type to the literal pending. It does not rewrite the string or add a runtime wrapper.

</details>

### Predict the output 3

```ts
const response = { ok: true } satisfies { ok: boolean };
console.log(response.ok);
```

<details><summary>Answer and reasoning</summary>

true. satisfies checks compatibility while preserving the expression's inferred type. It is erased before runtime.

</details>

```text
parse ─► bind ─► type check ─► emit JavaScript/source maps
             │           │
             └ symbols   └ diagnostics
```

> **Common misconception** A successful tsx run proves the program typechecks. Transformation and type checking are separate jobs.

> **Interview Question** What does tsc --noEmit do? **Model answer** It performs compiler analysis and reports diagnostics without writing JavaScript output.

### Task: choose the tool

For a local API script, a production build, and CI typechecking, select a tool for each and justify what it does. Difficulty: Medium. Reference: [tool roles task](../../solutions/ch12/tasks/tools.md).

## Strict configuration and module behavior

The course config uses strict to enable the main strict family of checks. noUncheckedIndexedAccess adds undefined to indexed reads that may miss. exactOptionalPropertyTypes distinguishes an omitted optional property from a property explicitly set to undefined. noImplicitOverride requires override when a derived method intentionally replaces a base method. verbatimModuleSyntax preserves imports marked as values and requires type-only imports to say type. module and moduleResolution set to nodenext follow Node's ESM and CommonJS package rules. ESM files use import/export and explicit module intent. NodeNext makes package type and file extensions matter.

```json
{
  "compilerOptions": {
    "target": "ES2024",
    "module": "NodeNext",
    "moduleResolution": "NodeNext",
    "strict": true,
    "noUncheckedIndexedAccess": true,
    "exactOptionalPropertyTypes": true,
    "noImplicitOverride": true,
    "verbatimModuleSyntax": true,
    "declaration": true,
    "sourceMap": true,
    "outDir": "dist"
  },
  "include": ["src/**/*.ts"]
}
```

The target controls emitted JavaScript syntax, not Node's installed capabilities. declarations produce .d.ts files for consumers, sourceMap connects emitted code to source, and outDir keeps generated files separate from source. A practical migration can add allowJs and checkJs, annotate boundary functions with JSDoc, then rename and refine files one at a time.

> **Idiomatic way** Keep tsc --noEmit in CI even when tsx is used locally.

### Task: strict migration stage

Enable noUncheckedIndexedAccess on a small JavaScript-to-TypeScript utility and fix the resulting possibly-undefined access. Difficulty: Hard. Reference: [migration task](../../solutions/ch12/tasks/migration.md).

## Chapter project: strict configuration parser

Migrate a configuration helper into strict TypeScript. The [project specification](../../solutions/ch12/project/README.md) defines every file, signatures, milestones, acceptance commands, and the reference implementation.

## Recap

- TypeScript checks source but JavaScript executes values.
- Types and assertions are erased.
- Runtime validation is necessary at trust boundaries.
- Structural typing checks required members rather than declaration identity.
- The compiler parses, binds, checks, and optionally emits.
- tsx transforms and runs; tsc performs the authoritative project check.
- Node type stripping does not typecheck or support every TypeScript transform.
- NodeNext resolution follows Node's package and ESM/CJS rules.

## Self-check quiz

1. Predict the output of the AccountId example.
2. Why can an asserted JSON type still be wrong at runtime?
3. What is the difference between tsx and tsc?
4. Which flag makes indexed reads include undefined?
5. Why does NodeNext care about package type and file extensions?

<details><summary>Answers</summary>

1. string ac-4 because the alias is erased.
2. Assertions change static checking only. They do not inspect or convert the value.
3. tsx runs transformed TypeScript for development. tsc checks the project's types and emits when configured to do so.
4. noUncheckedIndexedAccess.
5. Node's ESM and CommonJS module interpretation depends on file and package metadata.

</details>

## Further reading

- [TypeScript Handbook](https://www.typescriptlang.org/docs/handbook/intro.html), especially Everyday Types and Type Declarations.
- [TypeScript compiler options](https://www.typescriptlang.org/tsconfig/) and [Node TypeScript support](https://nodejs.org/api/typescript.html).
- [Node.js packages and module resolution](https://nodejs.org/api/packages.html).
- [ECMAScript specification](https://tc39.es/ecma262/): use it for runtime JavaScript semantics, not for TypeScript-only syntax.
- [MDN JavaScript guide](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide) and [javascript.info](https://javascript.info/).
