# Chapter 12 project: strict configuration parser

## Overview and learning goals

Migrate a small environment parser to strict TypeScript. Practice type erasure, literal unions, readonly data, safe parsing, NodeNext modules, Vitest, and tsc checks.

## Functional requirements

1. Parse PORT as decimal digits only and accept 1 through 65535.
2. Default an omitted PORT to 3000.
3. Accept NODE_ENV only as development, test, or production, defaulting to development.
4. Return a readonly RuntimeConfig with a numeric port and mode literal union.
5. Throw useful Error instances for invalid inputs.

## Non-functional requirements

Keep configuration parsing pure and independent of process.env. Use strict TypeScript and test invalid boundaries. Do not use assertions, any, or non-null assertions.

## File structure

```text
project/
├── package.json
├── README.md
├── tsconfig.json
├── src/
│   └── config.ts
└── test/
    └── config.test.ts
```

## File-by-file description

- package.json: scripts for tsc, Vitest, ESLint, Prettier, and build. It must not contain application logic.
- README.md: specification, tree, build guide, and acceptance checks. It must not contain the complete implementation.
- tsconfig.json: strict NodeNext compiler settings with noUncheckedIndexedAccess, exactOptionalPropertyTypes, noImplicitOverride, and verbatimModuleSyntax. It must exclude generated output.
- src/config.ts: exports RuntimeConfig, parsePort(input), and readRuntimeConfig(env). It must not read process.env or perform I/O.
- test/config.test.ts: Vitest cases for defaults, valid values, invalid ports, and unsupported mode. It must not depend on machine environment variables.

## Step-by-step build guide

1. Define the finite environment mode as a union of string literals.
2. Validate the raw string before converting it to a number.
3. Check the numeric port range after conversion.
4. Accept an environment-shaped object as a function argument so tests stay isolated.
5. Add Vitest cases at the lower and upper port boundaries and for malformed input.
6. Run typecheck, tests, lint, formatting, and build independently.

## Acceptance criteria

```bash
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All checks exit zero. Tests cover defaults, valid input, invalid port syntax/range, and mode validation.

## Stretch goals

- Add a validated log level union.
- Add a branded Port type created only by parsePort.
- Add a JSDoc-checked JavaScript predecessor and compare migration diagnostics.
