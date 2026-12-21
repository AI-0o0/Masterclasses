# Concurrent API-client primitives

## Overview and learning goals

Implement a bounded async mapper and a retry helper. Learn to preserve result order, limit downstream load, pass cancellation signals, and inject timing for deterministic tests.

## Functional requirements

1. mapConcurrent(items, limit, worker, signal) runs no more than limit worker calls at once.
2. Results preserve the input order even if completion order differs.
3. Invalid limits reject with RangeError and worker failures reject the aggregate.
4. retry(operation, options) performs at most attempts calls and waits only between failures.
5. Retry accepts injected sleep and an AbortSignal.

## Non-functional requirements

Use Node built-ins only. Do not make network requests in tests. Do not retry after cancellation. Keep helper functions independently testable.

## File structure

```text
project/
├── README.md
├── package.json
├── src/
│   ├── cli.js
│   └── client.js
└── test/
    └── client.test.js
```

## File-by-file description

| File                | Responsibility and exports                                             | Must not contain        |
| ------------------- | ---------------------------------------------------------------------- | ----------------------- |
| package.json        | ESM metadata and start, test, lint, format:check, build scripts        | Retry policy body       |
| README.md           | Requirements and acceptance commands                                   | Implementation bodies   |
| src/client.js       | mapConcurrent(items, limit, worker, signal), retry(operation, options) | Hard-coded API endpoint |
| src/cli.js          | Demonstrates bounded mapping                                           | Worker-pool internals   |
| test/client.test.js | Tests concurrency, ordering, errors, attempts, and injected sleep      | Real network calls      |

## Step-by-step build guide

1. Validate limit and allocate an indexed results array.
2. Start at most min(limit, item count) async workers.
3. Let each worker claim one shared index at a time and write to that result index.
4. Check AbortSignal before taking work and pass it to the worker.
5. Implement retries with an explicit attempt bound and injected sleep.
6. Test reordered completion, maximum active workers, rejection, and retry exhaustion.

## Acceptance criteria

Run npm test, npm run lint, npm run format:check, and npm run build. Three tests pass. npm start prints PAY-1, PAY-2, PAY-3 in input order.

## Stretch goals

- Add exponential backoff with injected deterministic jitter.
- Add a per-operation timeout that passes AbortSignal to fetch.
- Add a circuit breaker around repeated remote failures.
