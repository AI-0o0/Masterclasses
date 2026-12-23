# Chapter 20 project: observable service foundation

Build small, testable foundations for startup configuration, request-scoped logging, metrics, and health checks.

## Functional requirements

1. Parse PORT, DATABASE_URL, NODE_ENV, and LOG_LEVEL at startup with Zod.
2. Carry a request ID through asynchronous work with AsyncLocalStorage.
3. Create a Pino child logger with the request ID when a request context exists.
4. Count HTTP requests with bounded method/status labels.
5. Keep liveness independent from dependencies and readiness dependent on required services.

## Non-functional requirements

Fail fast on invalid config; never log secrets; do not use unbounded labels such as user ID, URL, or raw error text; keep registry and logger creation explicit for test isolation.

## File structure

```text
ch20-observable-service/
├── package.json
├── tsconfig.json
├── src/
│   ├── config.ts
│   ├── health.ts
│   └── observability.ts
└── test/
    └── observability.test.ts
```

## File-by-file contract

- package.json: pinned dependencies and scripts only.
- tsconfig.json: strict NodeNext compiler settings.
- src/config.ts: exports Config and parseConfig(input). It must not read process.env at module import time.
- src/health.ts: exports liveness() and readiness(checks). It must not create database clients.
- src/observability.ts: exports RequestContext, requestContext, createLogger(level), loggerForRequest(logger), and createMetrics(). It must not create high-cardinality labels.
- test/observability.test.ts: tests parsing, dependency checks, and rendered metric output without external services.

## Build guide

1. Define the environment schema and parse it once before listening.
2. Create a request context at ingress and use the stored ID in logs.
3. Construct a private metrics registry per application instance.
4. Add only bounded label values and verify a scrape string.
5. Keep liveness shallow and readiness explicit about dependencies needed to serve traffic.

## Acceptance criteria

```bash
npm install
npm run typecheck
npm test
npm run lint
npm run format:check
npm run build
```

All commands pass with five tests. No database or broker is contacted.

## Stretch goals

- Add an Express request-ID middleware and response header.
- Add OpenTelemetry trace context and correlate trace IDs with Pino fields.
- Add readiness deadlines and a metric for dependency check failures.
