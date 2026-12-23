# Concurrent payment lookup client

## Overview and learning goals

Reference for the [Chapter 09 specification](../../../projects/ch09-concurrent-client/README.md). Compose a bounded mapper with an abortable JSON GET client. The CLI uses local data URLs, so it can run offline.

## Functional requirements

1. `mapConcurrent(items, limit, worker, signal?)` returns ordered results, bounding unfinished calls. A failure stops new claims but does not roll back existing calls.
2. `retry(operation, options?)` defaults to three attempts, delays starting at 100 ms and doubling to a 30 s cap. Supply `shouldRetry`, `sleep` and `signal` for policy and control.
3. `getJson(url, options?)` retries only 502/503/504. One five-second default timeout covers all attempts, backoff and JSON reading. Pass `timeoutMs`, `signal`, `fetchImpl`, `attempts`, `delayMs` or `sleep` to override defaults.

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

| File                | Responsibility and exports                                        | Must not contain        |
| ------------------- | ----------------------------------------------------------------- | ----------------------- |
| package.json        | ESM metadata and start, test, lint, format:check, build scripts   | Retry policy body       |
| README.md           | Requirements and acceptance commands                              | Implementation bodies   |
| src/client.js       | Exports `mapConcurrent`, `retry`, `getJson` as described above    | Hard-coded API endpoint |
| src/cli.js          | Demonstrates bounded mapping                                      | Worker-pool internals   |
| test/client.test.js | Tests concurrency, ordering, errors, attempts, and injected sleep | Real network calls      |

## Step-by-step build guide

1. Validate limit and allocate an indexed results array.
2. Start at most min(limit, item count) async workers.
3. Let each worker claim one shared index at a time and write to that result index.
4. Check AbortSignal before taking work and pass it to the worker.
5. Implement retries with an explicit attempt bound and injected sleep.
6. Classify HTTP errors, combine caller and deadline signals and clear the timer in `finally` after awaiting the whole operation.
7. Test reordered completion, maximum active workers, rejection, retry exhaustion and abort during body reads.

## Acceptance criteria

Run `npm test`, `npm run lint`, `npm run format:check`, and `npm run build` here. Expect 12 project and 4 sibling task tests to pass. `npm start --silent` prints `PAY-1`, `PAY-2`, `PAY-3` on successive lines. The [stored output](../examples/project-demo/expected-output.txt) exercises the same entry point.

## Stretch goals

- Add jitter with an injected random source.
- Add a separate whole-batch cancellation budget.
- Add a circuit breaker around repeated remote failures.
