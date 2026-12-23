# Chapter 22 project: hexagonal transfer service

Build a small Express service whose application logic depends on ports rather than a database or message broker. The reference uses in-memory adapters so unit and HTTP tests remain deterministic.

## Functional requirements

1. POST /v1/transfers requires Idempotency-Key and a positive minor-unit amount.
2. A successful transfer is persisted through a repository port and an outbox event port.
3. Repeating the same key replays the result without a second event.
4. HTTP serializes bigint minor units as decimal strings.
5. The domain layer imports neither Express nor a concrete database client.

## Non-functional requirements

Use manual dependency injection, one error boundary, strict TypeScript, unit tests with fakes, and HTTP tests with Supertest. A PostgreSQL integration test and Testcontainers path are described but remain unverified unless Docker and a test database are configured.

## File structure

```text
ch22-hexagonal-service/
├── package.json
├── tsconfig.json
├── src/
│   ├── app.ts
│   └── domain.ts
└── test/
    └── app.test.ts
```

## File-by-file contract

- package.json: scripts and pinned runtime dependencies.
- tsconfig.json: strict NodeNext settings.
- src/domain.ts: TransferCommand, Transfer, repository/outbox ports, TransferService, and memory adapters. It must not import Express, Zod, or a database driver.
- src/app.ts: createApp(repository, outbox): Express, boundary validation, serialization, and error mapping. It must not construct global adapters.
- test/app.test.ts: unit-shaped HTTP tests with injected fakes. It must not call external services.

## Build guide

1. Define a domain command and result without framework types.
2. Add repository and outbox interfaces.
3. Compose the service with in-memory fakes in tests.
4. Make the idempotency key and request hash part of the durable transaction in a real adapter.
5. Add retry with exponential backoff and jitter for external publishing, and a circuit breaker around repeatedly failing dependencies.
6. Add integration tests against PostgreSQL and end-to-end tests against the assembled HTTP app.

## Acceptance criteria

```bash
npm install
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All commands pass with four tests. External database and Testcontainers tests are written as extensions and are unverified here.

## Stretch goals

- Add request-hash mismatch detection with a 409 response.
- Add an outbox worker fake and a consumer deduplication table.
- Add a contract test that compares the HTTP error shape with an OpenAPI document.
