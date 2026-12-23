# Chapter 13 project: typed payment state machine

## Overview and learning goals

Represent payment state with a discriminated union, narrow state-specific properties safely, parse unknown input, and require exhaustive handling.

## Functional requirements

1. Model pending, posted, and rejected payment states as a discriminated union.
2. Require paymentId for every state.
3. Require ledgerSequence only for posted and reason only for rejected.
4. Format each state without assertions or any.
5. Parse an unknown value into a Payment only when all required fields match.
6. Use a never-based exhaustive branch so a newly added state is checked.

## Non-functional requirements

Keep the model immutable, dependency-free, and independent of I/O. Test runtime behavior and a type-level status union using Vitest expectTypeOf.

## File structure

```text
project/
├── package.json
├── README.md
├── tsconfig.json
├── src/
│   └── payment.ts
└── test/
    └── payment.test.ts
```

## File-by-file description

- package.json: typecheck, Vitest, lint, format, and build scripts. It must not contain state-machine logic.
- README.md: specification and milestones. It must not contain the complete solution.
- tsconfig.json: strict NodeNext TypeScript configuration. It must exclude generated output.
- src/payment.ts: exports Payment, describePayment(payment), and parsePayment(value). It must not contain HTTP, database, framework, or process access.
- test/payment.test.ts: runtime tests and expectTypeOf assertion for the discriminant. It must not rely on type assertions to bypass checking.

## Step-by-step build guide

1. Give every state a literal status discriminant.
2. Put state-specific fields only on the state that owns them.
3. Narrow with switch and read fields only after narrowing.
4. Add an assertNever helper in the default branch.
5. Accept unknown at the parser boundary and validate every required field.
6. Add type tests alongside runtime tests.

## Acceptance criteria

```bash
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All checks pass. Tests cover each state, malformed unknown input, and the status union.

## Stretch goals

- Add legal transition commands and reject invalid state transitions.
- Add a version field and migration function for old persisted records.
- Add property-style tests proving all variants format without throwing.
