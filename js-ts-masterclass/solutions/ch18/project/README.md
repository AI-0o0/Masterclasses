# Chapter 18 project: Express payment service

Build a small production-shaped Express 5 service. The application factory is deliberately independent of a listening socket so tests can use Supertest.

## Functional requirements

1. GET /health returns 200 and { "status": "ok" }.
2. POST /v1/payments validates amountMinor, currency, and recipient.
3. The create endpoint requires Idempotency-Key and replays a stored result for a repeated key.
4. GET /v1/payments accepts a bounded limit query and sends Cache-Control and ETag.
5. Rejected async handlers reach one error middleware and return a stable error body.

## Non-functional requirements

Use strict TypeScript, Zod at the boundary, a single error response shape, a 16 KiB JSON limit, no secret values in logs, and tests for success, validation, replay, and failure paths. Keep transport concerns in the Express layer; a later chapter moves business logic behind ports.

## File structure

```text
ch18-express-in-depth/
├── package.json
├── tsconfig.json
├── src/
│   ├── app.ts
│   └── errors.ts
└── test/
    └── app.test.ts
```

## File-by-file contract

- package.json: scripts and dependencies. It must not contain application logic.
- tsconfig.json: strict NodeNext compiler settings. It must not loosen strictness.
- src/errors.ts: exports AppError and isAppError(error: unknown): error is AppError. It must not import Express.
- src/app.ts: exports createPaymentsApp(): Express; it owns routes and middleware composition. It must not call listen.
- test/app.test.ts: HTTP contract tests using Supertest. It must not reach an external service.

## Build guide

1. Define the Zod schemas and keep parsed data separate from request.body.
2. Add JSON size limits and request IDs before routes.
3. Implement idempotency storage keyed by the header. In a real service the key belongs in a database transaction.
4. Add one AppError hierarchy and one final error middleware.
5. Test an async rejection to prove Express 5 forwards it.
6. Add conditional caching and verify headers with Supertest.

## Acceptance criteria

```bash
npm install
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All commands pass. The tests report four passing tests.

## Stretch goals

- Store an idempotency request hash and return 409 when a key is reused with a different body.
- Add If-None-Match handling with a 304 response.
- Generate an OpenAPI document from route contracts.
