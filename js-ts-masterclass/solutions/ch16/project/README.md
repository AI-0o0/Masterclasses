# Chapter 16 project: validated runtime configuration

## Overview and learning goals

Build a strict configuration boundary using Zod and a fetch client that validates unknown JSON. Practice inferred input/output types, declarations for legacy modules, ESM NodeNext resolution, and strict async error handling.

## Functional requirements

1. Parse PORT as decimal digits and transform it to a number in the valid range.
2. Require a valid DATABASE_URL.
3. Default NODE_ENV and accept only development, test, or production.
4. Export ConfigInput and Config inferred from the Zod schema.
5. Parse an unknown transfer response and keep large integer amounts as decimal strings.
6. Reject malformed status and payload values with useful Error objects.
7. Provide a declaration file for a legacy untyped payment package.

## Non-functional requirements

Fail before application startup on invalid configuration. Use strict NodeNext ESM modules, no any, and runtime validation for external data. Tests must not contact a network service.

## File structure

```text
project/
├── package.json
├── README.md
├── tsconfig.json
├── types/
│   └── legacy-payment-sdk.d.ts
├── src/
│   ├── config.ts
│   └── transfer-client.ts
└── test/
    ├── config.test.ts
    └── transfer-client.test.ts
```

## File-by-file description

- package.json: Zod runtime dependency and typecheck/test/lint/format/build scripts. It must not contain application logic.
- README.md: this project specification and command guide. It must not contain the full reference implementation.
- tsconfig.json: strict NodeNext options and include patterns for source, tests, and declarations. It must exclude dist.
- types/legacy-payment-sdk.d.ts: ambient declaration for the legacy package. It must describe only the public API and contain no runtime implementation.
- src/config.ts: exports configSchema, ConfigInput, Config, and loadConfig(input). It must not read process.env directly or continue with invalid config.
- src/transfer-client.ts: exports TransferResponse and fetchTransfer(fetcher, url). It must treat response JSON as unknown and must not trust assertions.
- test/config.test.ts: tests input parsing, defaults, errors, and inferred types. It must not depend on actual environment variables.
- test/transfer-client.test.ts: tests valid and invalid response payloads with a fake fetch. It must not use a live network.

## Step-by-step build guide

1. Define a Zod schema for the raw string environment inputs.
2. Transform the port only after syntax validation and apply numeric bounds.
3. Infer input and output types from the same schema.
4. Fail fast with safe, useful field-specific error messages.
5. Assign response.json() to unknown and narrow every required field.
6. Add a declaration for an untyped legacy package and import its type only where used.
7. Run tsc, tests, lint, formatting, and build.

## Acceptance criteria

```bash
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All checks pass without a live database or HTTP endpoint. Tests prove malformed input is rejected before use.

## Stretch goals

- Add secret redaction rules before validation errors are logged.
- Add project references for a separate shared contracts package.
- Add an Express Request declaration augmentation in a workspace that has Express types installed.
