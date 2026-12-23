# Chapter 15 project: Result and branded Money library

## Overview and learning goals

Implement a reusable library using generic Result values, branded bigint minor-unit Money, checked arithmetic, and compile-time type tests.

## Functional requirements

1. Define Result<Value, ErrorValue> as a success/error discriminated union.
2. Provide ok, err, mapResult, and flatMapResult.
3. Brand Money minor units so ordinary bigints are not assignable directly.
4. Support USD and EUR metadata and reject cross-currency addition.
5. Check the configured minor-unit magnitude and throw on overflow.
6. Serialize BigInt minor units as strings.

## Non-functional requirements

Use no any, runtime I/O, or third-party runtime packages. Keep type-level helpers readable and expose only constructors that preserve invariants. Test static shape with expectTypeOf and runtime behavior with Vitest.

## File structure

```text
project/
├── package.json
├── README.md
├── tsconfig.json
├── src/
│   ├── money.ts
│   └── result.ts
└── test/
    └── library.test.ts
```

## File-by-file description

- package.json: strict checking and Vitest quality commands. It must not contain library implementation.
- README.md: project contract, tree, build steps, and acceptance criteria. It must not include complete source code.
- tsconfig.json: strict NodeNext compiler settings and declaration output. It must exclude dist from input.
- src/result.ts: exports Result, ok, err, mapResult, and flatMapResult with generic signatures. It must not throw for ordinary domain errors represented by Err.
- src/money.ts: exports Currency, Money, money(minor, currency), addMoney(left, right), and serializeMoney(value). It must not accept floating-point numbers or expose a mutable amount.
- test/library.test.ts: tests success/error mapping, currency checking, overflow, string serialization, and Result narrowing. It must not use assertions to bypass the library's types.

## Step-by-step build guide

1. Model Result with an ok discriminant and variant-specific value/error.
2. Implement map and flatMap by branching on the discriminant.
3. Add a unique-symbol brand to minor units and keep the brand symbol private.
4. Create a constructor that checks representable range.
5. Check currency before adding minor units.
6. Convert bigint to a string at the JSON boundary.
7. Add runtime and expectTypeOf tests.

## Acceptance criteria

```bash
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All checks pass. Tests cover currency mismatch, overflow, safe JSON representation, and Result success/error paths.

## Stretch goals

- Add subtractMoney with a configurable overdraft rule.
- Add a branded Email constructor with normalization.
- Add a conditional type that extracts the value or error type from Result and test distribution.
